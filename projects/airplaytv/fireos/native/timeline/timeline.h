#pragma once

#include "projects/airplaytv/core/audio/catchup.h"

#include <atomic>
#include <cstddef>
#include <cstdint>

// Connect the decoder's packet timestamps and the output callback's PCM cursor.
class TimelineRecovery {
    const int channels;
    ResumeBurst resume;
    Catchup catchup;
    std::atomic<uint32_t> skippedFrames{0};

public:
    using Clock = ResumeBurst::Clock;
    static constexpr Clock realtimeNs = ResumeBurst::realtimeNs;
    TimelineRecovery(int channels, Clock clock)
        : channels(channels), resume(clock) {}

    // Producer only. A discontinuity invalidates the current burst.
    void observe(int64_t ptsNs, bool restarted, size_t end) {
        resume.observe(ptsNs, restarted, end);
    }

    void cancel() { resume.cancel(); }

    // Consumer only. Leave the marker pending while a prior block can supply
    // the whole callback. Consume it when we actually advance the ring cursor.
    template<class Ring>
    size_t read(Ring &ring, int16_t *out, size_t need, size_t target, bool &adjusted) {
        const size_t skip = catchup.willRead(need) ? resume.take(ring, need, target) : 0;
        const size_t got = catchup.read(ring, out, need, target, adjusted, skip);
        if (skip) skippedFrames.fetch_add(skip / channels, std::memory_order_relaxed);
        return got;
    }

    // Reset queued work on reprime, preserving the session's diagnostic count.
    void reset() {
        catchup.reset();
        resume.reset();
    }

    uint32_t resyncFrames() const { return skippedFrames.load(std::memory_order_relaxed); }
};
