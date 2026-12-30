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
    check(sizeof(stats) == 44, "packed timeline diagnostics");
}

namespace {
enum class Burst { Resume, MissingPts, NoUnderrun, StaleOnly, Paced };
int64_t testNow;

void resumeBurst(Burst scenario) {
    constexpr int callbackFrames = 1536;
    constexpr int packetFrames = 480;
    constexpr int level = 12000;
    testNow = 1800000000LL * NS_PER_SEC;
    TimelineBuffer timeline(44100, 2, 90, 95, [] { return testNow; });
    int16_t output[callbackFrames * 2];
    int16_t packet[packetFrames * 2];
    auto writePacket = [&](int64_t pts, int left) {
        for (int i = 0; i < packetFrames; ++i) {
            packet[2 * i] = left;
            packet[2 * i + 1] = -left;
        }
        timeline.notePacket(pts);
        timeline.write(packet, 2 * packetFrames, pts);
    };

    // Play three callbacks, then simulate the pause by running dry.
    const int64_t nowNs = testNow;
    constexpr int64_t packetNs = packetFrames * NS_PER_SEC / 44100;
    for (int i = 0; i < 10; ++i) writePacket(nowNs - (10 - i) * packetNs, level);
    for (int i = 0; i < 3; ++i) timeline.read(output, callbackFrames);
    check(output[0] == level && output[1] == -level, "normal pre-pause playback");
    const bool starved = scenario != Burst::NoUnderrun;
    if (starved) timeline.read(output, callbackFrames);
    check(timeline.debugInfo().metrics.underruns == (starved ? 1u : 0u), "pre-burst underrun count");

    // Replay the measured 320-packet burst. The last 500 ms has the opposite
    // stereo polarity so a hard cut, a channel swap or a mute is detectable.
    int64_t start = nowNs - 3'250'000'000LL;
    if (scenario == Burst::Paced) {
        // Interleave 320 packets over 25 output callbacks (~870 ms), then
        // return to real time for 20 s. Check every stereo sample.
        constexpr int64_t callbackNs = callbackFrames * NS_PER_SEC / 44100;
        start = nowNs + 25 * callbackNs + 170000000 - 320 * packetNs;
        int sent = 0;
        for (int tick = 1; tick <= 600; ++tick) {
            testNow += callbackNs;
            int limit = tick <= 25 ? tick * 320 / 25 : 320 + (tick - 25) * callbackFrames / packetFrames;
            while (sent < limit) writePacket(start + sent++ * packetNs, level);
            timeline.read(output, callbackFrames);
            for (int i = 0; i < callbackFrames; ++i)
                check(output[2 * i] == level && output[2 * i + 1] == -level, "gap in paced recovery");
            const auto stats = timeline.debugInfo();
            if (tick >= 25)
                check(stats.resyncFrames > 0 && stats.backlogMs < 250, "paced recovery too slow");
            check(stats.metrics.underruns == 1 && stats.metrics.drops == 0, "paced recovery lost data");
        }
        return;
    }
    if (scenario == Burst::StaleOnly) start -= 2 * NS_PER_SEC;
    for (int i = 0; i < 320; ++i) {
        const int64_t pts = scenario == Burst::MissingPts ? 0 : start + i * packetNs;
        writePacket(pts, i < 274 ? level : -level);
    }
    timeline.read(output, callbackFrames);
    const auto stats = timeline.debugInfo();
    check(stats.metrics.underruns == (starved ? 1u : 0u), "underrun during recovery");
    if (scenario != Burst::Resume) {
        check(stats.resyncFrames == 0 && stats.backlogMs > 3000, "unsafe timestamp skip");
        check(output[0] == level && output[1] == -level, "preserve queued audio");
        return;
    }

    check(stats.resyncFrames > 0 && stats.backlogMs < 250, "catch up on first callback");
    check(output[0] >= level - 100 && output[2 * callbackFrames - 2] == -level, "crossfade endpoints");
    for (int i = 0; i < callbackFrames; ++i) {
        check(std::abs(output[2 * i] + output[2 * i + 1]) <= 1, "stereo alignment");
        if (i > 0) {
            const int step = output[2 * i - 2] - output[2 * i];
            check(step >= 0 && step < 100, "smooth transition to current audio");
        }
    }
}
}  // namespace

int main() {
    timingCounters();
    normalAndReset();
    quietBurst();
    audibleBurst();
    resumeBurst(Burst::Resume);
    resumeBurst(Burst::Paced);
    resumeBurst(Burst::MissingPts);
    resumeBurst(Burst::NoUnderrun);
    resumeBurst(Burst::StaleOnly);
}
