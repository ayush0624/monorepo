#include "projects/airplaytv/core/audio/catchup.h"

#include <algorithm>
#include <cmath>
#include <cstdint>
#include <cstdio>
#include <cstdlib>
#include <vector>

namespace {
constexpr size_t second = 44100 * 2;  // interleaved stereo samples
constexpr size_t target = second * 90 / 1000;

void check(bool ok, const char *message) {
    if (!ok) {
        std::fprintf(stderr, "%s\n", message);
        std::abort();
    }
}

// Contiguous interleaved PCM with a forward-only sample cursor.
class PcmCursor {
    size_t position = 0;

public:
    std::vector<int16_t> samples;

    size_t head() const { return position; }
    size_t available() const { return samples.size() - position; }

    void skip(size_t count) {
        check(count <= available(), "skipped past available PCM");
        position += count;
    }

    void peek(int16_t *out, size_t count) const {
        check(count <= available(), "read past available PCM");
        std::copy_n(samples.begin() + position, count, out);
    }

    size_t read(int16_t *out, size_t count) {
        count = std::min(count, available());
        peek(out, count);
        skip(count);
        return count;
    }
};

void normalAndReset() {
    Catchup catchup;
    PcmCursor pcm;
    pcm.samples.assign(3 * target, 4200);
    int16_t first[2];
    bool adjusted = false;
    check(catchup.read(pcm, first, 2, target, adjusted) == 2 && adjusted, "partial block");
    pcm.skip(pcm.available());
    catchup.reset();

    // Pending samples from the previous session must not leak through.
    std::vector<int16_t> input(target), output(target + 2);
    for (size_t i = 0; i < target; ++i) input[i] = static_cast<int16_t>(int(i) - 4000);
    pcm.samples.insert(pcm.samples.end(), input.begin(), input.end());
    adjusted = false;
    check(catchup.read(pcm, output.data(), output.size(), target, adjusted) == target,
          "short read must return actual sample count");
    check(!adjusted && std::equal(input.begin(), input.end(), output.begin()), "unaltered normal audio");
}

void quietBurst() {
    Catchup catchup;
    PcmCursor pcm;
    pcm.samples.resize(2 * second + 2 * target);
    std::fill(pcm.samples.begin() + 2 * second, pcm.samples.end(), 12000);
    bool adjusted = false;
    int16_t output[384];
    for (int i = 0; i < 24; ++i) {
        check(catchup.read(pcm, output, 384, target, adjusted) == 384, "quiet read");
        if (output[383] == 12000) {
            check(adjusted && pcm.available() >= target, "retain cushion after quiet burst");
            return;
        }
    }
    check(false, "two seconds of silence delayed audio by more than 105 ms");
}

void audibleBurst() {
    // Each search window contains a perfect match at a multiple of 88 frames.
    // Exact output checks phase, pitch, stereo alignment and continuity across reads.
    int16_t cycle[176];
    for (int i = 0; i < 88; ++i) {
        cycle[2 * i] = static_cast<int16_t>(30000 * std::sin(i * 6.283185307179586 / 88));
        cycle[2 * i + 1] = -cycle[2 * i];
    }
    PcmCursor pcm;
    Catchup catchup;
    auto feed = [&](size_t count) {
        for (size_t i = 0; i < count; ++i) pcm.samples.push_back(cycle[pcm.samples.size() % 176]);
    };
    feed(2 * second);
    size_t played = 0;
    int16_t output[3072];
    bool adjusted = false;
    while (played < 20 * second) {
        for (size_t count : {384, 1024, 3072, 514}) {
            feed(count);
            check(catchup.read(pcm, output, count, target, adjusted) == count, "audible underrun");
            for (size_t i = 0; i < count; ++i)
                check(output[i] == cycle[played++ % 176], "audible discontinuity");
        }
    }
    check(adjusted && pcm.available() <= 2 * target && pcm.available() >= target,
          "audible queue did not recover within 20 seconds");
}

void resumeBurst() {
    constexpr int64_t nowNs = 1'700'000'000'000'000'000LL;
    constexpr int level = 12000;
    constexpr size_t callback = 1536 * 2;
    ResumeBurst burst([] { return nowNs; });
    PcmCursor pcm;
    // The measured burst delivered 320 packets in quick succession. Its first
    // packet is old, and the final packets are ahead of the playback clock.
    for (int i = 0; i < 320; ++i) {
        const int left = i < 274 ? level : -level;
        for (int frame = 0; frame < 480; ++frame) {
            pcm.samples.push_back(left);
            pcm.samples.push_back(-left);
        }
        const int64_t pts = nowNs - 3'250'000'000LL + i * 480'000'000'000LL / 44100;
        burst.observe(pts, i == 0, pcm.samples.size());
        if (i == 270) check(burst.take(pcm, callback, target) == 0, "wait for live samples");
    }
    const size_t skip = burst.take(pcm, callback, target);
    check(skip > 0 && skip % 2 == 0, "skip stale stereo frames");
    check(burst.take(pcm, callback, target) == 0, "consume marker only once");

    Catchup catchup;
    int16_t output[callback];
    bool adjusted = false;
    check(catchup.read(pcm, output, callback, target, adjusted, skip) == callback,
          "underrun during recovery");
    check(adjusted && pcm.available() >= target && pcm.available() < second / 4,
          "recover within one callback while preserving the cushion");
    check(output[0] == level && output[callback - 2] == -level, "crossfade endpoints");
    for (size_t i = 0; i < callback; i += 2) {
        check(output[i] == -output[i + 1], "preserve stereo phase");
        if (i > 0) {
            const int step = output[i - 2] - output[i];
            check(step >= 0 && step < 100, "smooth transition to live samples");
        }
    }
}
}  // namespace

int main() {
    normalAndReset();
    quietBurst();
    audibleBurst();
    resumeBurst();
}
