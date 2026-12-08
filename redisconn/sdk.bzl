"""Prepare the SDK source from Common's public Go library provider."""

load("@io_bazel_rules_go//go:def.bzl", "GoInfo")

def _sdk_dial_source_impl(ctx):
    sources = [source for source in ctx.attr.adapter[GoInfo].srcs if source.basename == "dial.go"]
    if len(sources) != 1:
        fail("Expected one dial.go in the native Redis adapter")
    ctx.actions.symlink(output = ctx.outputs.out, target_file = sources[0])
    return [DefaultInfo(files = depset([ctx.outputs.out]))]

sdk_dial_source = rule(
    implementation = _sdk_dial_source_impl,
    attrs = {
        "adapter": attr.label(providers = [GoInfo], mandatory = True),
        "out": attr.output(mandatory = True),
    },
)
