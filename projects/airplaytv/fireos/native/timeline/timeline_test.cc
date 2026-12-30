#include "timeline_buffer.h"

#include <cstdio>
#include <cstdlib>

namespace {
void check(bool ok, const char *message) {
    if (!ok) {
        std::fprintf(stderr, "%s\n", message);
        std::abort();
    }
}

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
    resumeBurst(Burst::Resume);
    resumeBurst(Burst::Paced);
    resumeBurst(Burst::MissingPts);
    resumeBurst(Burst::NoUnderrun);
    resumeBurst(Burst::StaleOnly);
}
