#pragma once

#include <algorithm>
#include <atomic>
#include <ctime>
#include <cstdint>
#include <cstdlib>
#include <cstring>
#include <limits>

// The decoder can deliver seconds of old PCM at once after starvation.
// Publish a position only once the same burst reaches live audio. The
// producer never moves the read cursor or discards an arriving packet.
class ResumeBurst {
public:
    using Clock = int64_t (*)();
    static int64_t realtimeNs() {
        // AirPlay local PTS uses Unix time, not the monotonic callback clock.
        timespec ts{};
        if (clock_gettime(CLOCK_REALTIME, &ts) != 0) return 0;
        return int64_t(ts.tv_sec) * 1000000000LL + ts.tv_nsec;
    }
    explicit ResumeBurst(Clock clock) : clock(clock) {}

private:
    const Clock clock;
    // Stereo sample positions are even, including across counter wrap.
    static constexpr size_t none = 1;
    std::atomic<size_t> marker{none};
    std::atomic<bool> tracking{false};  // Output restart may reset during decode.

public:
    void cancel() { tracking.store(false, std::memory_order_relaxed); }

    void observe(int64_t ptsNs, bool restarted, size_t end) {
        if (!restarted && !tracking.load(std::memory_order_relaxed)) return;

        const int64_t now = clock();
        if (!now) return cancel();
        constexpr int64_t ms = 1000000;
        if (restarted) {
            tracking = ptsNs >= now - 8000 * ms && ptsNs < now - 350 * ms;
            return;
        }
        if (ptsNs < now + 110 * ms) return;
        cancel();
        // A large forward timestamp jump is not evidence of live playback.
        if (ptsNs <= now + 150 * ms) marker.store(end, std::memory_order_release);
    }

    void reset() {
        cancel();
        marker.store(none, std::memory_order_relaxed);
    }

    // Consumer only. Keep at least 160 ms including the crossfade, and
    // always enough for this callback plus a full playout cushion.
    template<class Ring>
    size_t take(const Ring &ring, size_t need, size_t target) {
        if (marker.load(std::memory_order_acquire) == none) return 0;
        const size_t end = marker.exchange(none, std::memory_order_acquire);
        const size_t queued = end - ring.head();
        constexpr size_t samplesPerSecond = 44100 * 2;
        const size_t reserve = std::max(samplesPerSecond * 160 / 1000, target + need + samplesPerSecond / 50);
        if (queued > ring.available() || queued < samplesPerSecond / 2 || queued <= reserve) return 0;
        return queued - reserve;
    }
};

// Consumer-only, for the pinned receiver's 44.1 kHz stereo PCM stream.
// No allocations, locks or changes to the device's output rate.
class Catchup {
    static constexpr size_t block = 882;  // 20 ms of stereo frames
    static constexpr size_t overlap = 352;
    static constexpr size_t search = 44;
    static constexpr size_t maxAdvance = 176;
    int16_t scratch[2 * (block + maxAdvance + search)];
    size_t pending = 0;

    // Keep the end of any partially delivered block, then blend the old
    // and new waveforms over 8 ms. Both channels use the same ramp.
    template<class Ring>
    void splice(Ring &ring, size_t skip) {
        int16_t old[2 * overlap];
        ring.peek(old, 2 * overlap);
        ring.skip(skip);
        ring.read(scratch, 2 * block);
        for (int i = 0; i < int(overlap); ++i) {
            for (int channel = 0; channel < 2; ++channel) {
                const int j = 2 * i + channel;
                scratch[j] = old[j] + (scratch[j] - old[j]) * i / (int(overlap) - 1);
            }
        }
        pending = 2 * block;
    }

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
    bool willRead(size_t need) const { return pending < need; }

    template<class Ring>
    size_t read(Ring &ring, int16_t *out, size_t need, size_t target, bool &adjusted, size_t skip = 0) {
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
            if (skip) {
                splice(ring, skip);
                skip = 0;
                adjusted = true;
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
