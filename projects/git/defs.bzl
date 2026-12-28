"""Build gt and provide its pinned companion to both Bazel and Homebrew."""

load("@rules_go//go:def.bzl", "go_binary", "go_test")
load("//bazel/homebrew:defs.bzl", "brew_install")

_SPICE = "@git_spice//:git-spice"

def gt_binary(name, **kwargs):
    go_binary(
        name = name,
        basename = "gt",
        data = [_SPICE],
        **kwargs
    )
    brew_install(
        name = "install",
        formula = "gt",
        binary = ":" + name,
        runfiles = {"git_spice/git-spice": _SPICE},
    )

def gt_test(name, **kwargs):
    go_test(
        name = name,
        data = [_SPICE],
        **kwargs
    )
