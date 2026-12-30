#pragma once

#include <algorithm>
#include <cstdint>
#include <cstdlib>
#include <cstring>
#include <limits>

// Consumer-only, for the pinned receiver's 44.1 kHz stereo PCM stream.
// No allocations, locks or changes to the device's output rate.
class Catchup {
    static constexpr size_t block = 882;  // 20 ms of stereo frames
    static constexpr size_t overlap = 352;
    static constexpr size_t search = 44;
    static constexpr size_t maxAdvance = 176;
    int16_t scratch[2 * (block + maxAdvance + search)];
    size_t pending = 0;

    // Find a similar waveform in both channels at the same offset. Crossfade
    // overlapping sections rather than splicing across a sample discontinuity.
    size_t compress(size_t advance) {
        const size_t join = (block - overlap) / 2;
        size_t best = advance;
        int64_t bestError = std::numeric_limits<int64_t>::max();
        for (size_t shift = advance - search; shift <= advance + search; ++shift) {
            int64_t error = 0;
            for (size_t i = 2 * join; i < 2 * (join + overlap); i += 8) {
                for (size_t ch = 0; ch < 2; ++ch) {
                    int64_t delta = scratch[i + ch] - scratch[i + ch + 2 * shift];
                    error += delta * delta;
                }
            }
            if (error < bestError) {
                best = shift;
                bestError = error;
            }
        }
        for (size_t i = 0; i < overlap; ++i) {
            for (size_t ch = 0; ch < 2; ++ch) {
                const size_t j = 2 * (join + i) + ch;
                const int weight = static_cast<int>(i);
                scratch[j] += (scratch[j + 2 * best] - scratch[j]) * weight / int(overlap);
            }
        }
        const size_t tail = 2 * (join + overlap);
        memmove(scratch + tail, scratch + tail + 2 * best, (2 * block - tail) * sizeof(int16_t));
        return best;
    }

public:
    void reset() { pending = 0; }

    template<class Ring>
    size_t read(Ring &ring, int16_t *out, size_t need, size_t target, bool &adjusted) {
        size_t done = 0;
        // Bound the search even if seconds of digital silence arrive at once.
        size_t quietBudget = 32 * block;
        while (done < need) {
            if (pending) {
                size_t n = std::min(need - done, pending);
                memcpy(out + done, scratch + 2 * block - pending, n * sizeof(int16_t));
                done += n;
                pending -= n;
                continue;
            }
            const size_t available = ring.available();
            if (available <= std::max(2 * target, target + need - done + 2 * block)) {
                return done + ring.read(out + done, need - done);
            }
            if (quietBudget) {
                ring.peek(scratch, 2 * block);
                size_t quiet = 0;
                while (quiet < block && std::abs(int(scratch[2 * quiet])) <= 8 &&
                       std::abs(int(scratch[2 * quiet + 1])) <= 8) ++quiet;
                if (quiet == block) {
                    ring.skip(2 * block);
                    quietBudget -= block;
                    adjusted = true;
                    continue;
                }
            }
            const size_t advance = available > target + 44100 ? maxAdvance : 88;
            const size_t window = 2 * (block + advance + search);
            if (available < window) return done + ring.read(out + done, need - done);
            ring.peek(scratch, window);
            const size_t shift = compress(advance);
            ring.skip(2 * (block + shift));
            adjusted = true;
            pending = 2 * block;
        }
        return done;
    }
};
