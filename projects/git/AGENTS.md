# gt

Run `bazel run --config=brew //projects/git:install` to publish and install or upgrade `local/test/gt`. To publish only, append `-- --publish-only` and later run `brew upgrade local/test/gt`. The local tap only sees builds published on this machine.

Delegate stack operations to git-spice. Keep the Cobra commands in `commands/`, subprocess handling in `repository/`, and shared Testify fixtures in `testing/`. Exercise worktree behavior in temporary repositories. Read `bazel/AGENTS.md` before changing packaging or Gazelle directives.
