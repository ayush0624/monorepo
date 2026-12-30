"""Android ABIs and shared libraries supplied by the pinned receiver APK."""

ABI_BY_CPU = {
    "armv7": "armeabi-v7a",
    "aarch64": "arm64-v8a",
}

BRIDGE_LIBRARIES = ["libairplay_native.so", "libc++_shared.so", "liboboe.so"]

# The receiver loads libcrypto at runtime. The audio bridge does not link it.
RUNTIME_LIBRARIES = BRIDGE_LIBRARIES + ["libcrypto.so"]
