#include "timeline_buffer.h"

#include <cmath>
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

void normalAndReset() {
    Catchup catchup;
    SpscRing ring(4 * target);
    std::vector<int16_t> queued(3 * target, 4200);
    check(ring.write(queued.data(), queued.size()) == queued.size(), "initial write");
    int16_t first[2];
    bool adjusted = false;
    check(catchup.read(ring, first, 2, target, adjusted) == 2 && adjusted, "partial block");
    ring.skip(ring.available());
    catchup.reset();

    // Pending samples from the previous session must not leak through.
    std::vector<int16_t> input(target), output(target + 2);
    for (size_t i = 0; i < target; ++i) input[i] = static_cast<int16_t>(i - 4000);
    check(ring.write(input.data(), target) == target, "normal write");
    adjusted = false;
    check(catchup.read(ring, output.data(), output.size(), target, adjusted) == target,
          "short read must return actual sample count");
    check(!adjusted && std::equal(input.begin(), input.end(), output.begin()), "unaltered normal audio");
}

void quietBurst() {
    Catchup catchup;
    SpscRing ring(3 * second);
    std::vector<int16_t> input(2 * second + 2 * target);
    std::fill(input.begin() + 2 * second, input.end(), 12000);
    check(ring.write(input.data(), input.size()) == input.size(), "quiet write");
    bool adjusted = false;
    int16_t output[384];
    for (int i = 0; i < 24; ++i) {
        check(catchup.read(ring, output, 384, target, adjusted) == 384, "quiet read");
        if (output[383] == 12000) {
            check(adjusted && ring.available() >= target, "retain cushion after quiet burst");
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
    SpscRing ring(3 * second);
    Catchup catchup;
    size_t written = 0;
    auto feed = [&](size_t count) {
        std::vector<int16_t> input(count);
        for (auto &sample : input) sample = cycle[written++ % 176];
        check(ring.write(input.data(), count) == count, "ring overflow");
    };
    feed(2 * second);
    size_t played = 0;
    int16_t output[3072];
    bool adjusted = false;
    while (played < 20 * second) {
        for (size_t count : {384, 1024, 3072, 514}) {
            feed(count);
            check(catchup.read(ring, output, count, target, adjusted) == count, "audible underrun");
            for (size_t i = 0; i < count; ++i)
                check(output[i] == cycle[played++ % 176], "audible discontinuity");
        }
    }
    check(adjusted && ring.available() <= 2 * target && ring.available() >= target,
          "audible queue did not recover within 20 seconds");
}
}  // namespace

void timingCounters() {
    TimelineBuffer timeline(44100, 2, 90, 95);
    int16_t samples[384] = {};
    timeline.notePacket(123456789012345LL);
    timeline.write(samples, 384, 0);
    timeline.read(samples, 96);
    const auto stats = timeline.debugInfo();
    check(stats.packets == 1 && stats.packetPtsNs == 123456789012345LL, "packet timing");
    check(stats.decodedFrames == 192 && stats.requestedFrames == 96, "frame units during priming");
    check(sizeof(stats) == 40, "packed timeline diagnostics");
}

int main() {
    timingCounters();
    normalAndReset();
    quietBurst();
    audibleBurst();
}
