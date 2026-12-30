"""Build the JNI audio bridge against the packaged receiver and Oboe libraries."""

_TARGETS = {
    "armeabi-v7a": "armv7a-linux-androideabi25",
    "arm64-v8a": "aarch64-linux-android25",
}

def _audio_bridge_impl(ctx):
    root = ctx.label.workspace_root
    source_dir = root + "/server/app/src/main/cpp/"
    clang = ctx.file._clang
    tools = ctx.attr._tools[DefaultInfo].files
    sources = depset(ctx.files.srcs, transitive = [tools])
    outputs = []
    for abi, target in _TARGETS.items():
        prefix = ctx.label.name + "/" + abi + "/"
        flags = [
            "-no-canonical-prefixes",
            "--target=" + target,
            "--sysroot=" + clang.dirname + "/../sysroot",
        ]
        compile_flags = flags + [
            "-O2",
            "-fPIC",
            "-fvisibility=hidden",
            "-DANDROID",
            "-D__STDC_CONSTANT_MACROS",
            "-DPLIST_210",
            "-DTARGET_RT_LITTLE_ENDIAN=1",
            "-I" + root + "/ux/lib",
            "-I" + root + "/config",
            "-I" + root + "/ffmpeg",
            "-I" + root + "/prefab/modules/oboe/include",
        ]
        objects = []
        for source in ["android_raop_callbacks.c", "native_bridge.cpp", "audio_engine.cpp"]:
            obj = ctx.actions.declare_file(prefix + source + ".o")
            language = ["-std=c17"] if source.endswith(".c") else ["-std=c++17", "-fvisibility-inlines-hidden"]
            ctx.actions.run(
                executable = clang,
                inputs = sources,
                outputs = [obj],
                arguments = compile_flags + language + ["-c", source_dir + source, "-o", obj.path],
                mnemonic = "CompileAirPlayAudio",
            )
            objects.append(obj)

        libs = [lib for lib in ctx.files.libs if lib.dirname.split("/")[-1] == abi]
        output = ctx.actions.declare_file(prefix + "libairplay_audio.so")
        ctx.actions.run(
            executable = clang,
            inputs = depset(objects + libs + ctx.files.srcs, transitive = [tools]),
            outputs = [output],
            arguments = flags + ["-shared", "-nostdlib++"] + [obj.path for obj in objects] + [
                "-L" + libs[0].dirname,
                "-lairplay_native",
                "-loboe",
                "-lc++_shared",
                "-lmediandk",
                "-llog",
                "-landroid",
                "-lm",
                "-Wl,-Bsymbolic,-z,defs,-z,max-page-size=16384,-soname,libairplay_audio.so",
                "-Wl,--version-script=" + root + "/exports.map",
                "-o",
                output.path,
            ],
            mnemonic = "LinkAirPlayAudio",
        )
        outputs.append(output)
    return [DefaultInfo(files = depset(outputs))]

audio_bridge = rule(
    implementation = _audio_bridge_impl,
    attrs = {
        "srcs": attr.label_list(allow_files = True, mandatory = True),
        "libs": attr.label(mandatory = True),
        "_clang": attr.label(default = "@androidndk//:clang", allow_single_file = True, cfg = "exec"),
        "_tools": attr.label(default = "@androidndk//:tools", cfg = "exec"),
    },
)
