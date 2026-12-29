"""Compose independently reloadable services around a persistent Postgres instance."""

load("@rules_itest//:itest.bzl", "itest_service", "itest_service_group", "itest_task")

_LAUNCHER = "//bazel/devserver"

def devserver(name, postgres, apps, services = [], **kwargs):
    """Start each app after migration, alongside optional native rules_itest services."""
    target = "//%s:%s" % (native.package_name(), name)
    upgrade = name + "_upgrade"
    itest_task(
        name = upgrade,
        exe = _LAUNCHER,
        args = [target, "$(rlocationpath %s)" % postgres],
        data = [postgres],
        hygienic = False,
        **kwargs
    )
    members = []
    for app in apps:
        label = native.package_relative_label(app)
        component = name + "_" + label.package.replace("/", "_") + "_" + label.name
        itest_service(
            name = component,
            exe = _LAUNCHER,
            args = [target, "$(rlocationpath %s)" % app],
            # A schema change must also restart each database consumer.
            data = [app, postgres],
            deps = [":" + upgrade],
            shutdown_signal = "SIGTERM",
            shutdown_timeout = "5s",
            hygienic = False,
            **kwargs
        )
        members.append(":" + component)
    itest_service_group(
        name = name,
        services = members + services,
        hygienic = False,
        **kwargs
    )
