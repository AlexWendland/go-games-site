{ pkgs, lib, config, inputs, ... }:

{
  packages = [
    pkgs.go-tools
    pkgs.golangci-lint
    pkgs.govulncheck
    pkgs.fd # For import sorting
    pkgs.gnumake
  ];

  languages.go = {
    enable = true;
  };

  languages.javascript = {
    directory = "./ui/";
    enable = true;
    npm = {
      enable = true;
      install.enable = true;
    };
  };

  git-hooks.hooks = {
    # Go hooks
    govet.enable = true;
    golangci-lint.enable = true;
    gotest.enable = true;
    goimports = {
      enable = true;
      name = "goimports";
      entry = "bash -c 'fd -e go --exec goimports -l | grep -q . && { echo \"Run make fmt to fix import ordering\"; exit 1; } || exit 0'";
      pass_filenames = false;
      always_run = true;
    };

    # Runs at pre-push (not pre-commit) to avoid running tests twice per commit.
    go-coverage-check = {
      enable = true;
      name = "Go coverage check";
      entry = "make coverage-check";
      pass_filenames = false;
      stages = [ "pre-push" ];
    };

    # Frontend hooks
    ui-typecheck = {
      enable = true;
      name = "TypeScript type check";
      entry = "bash -c 'cd ui && npx tsc --noEmit'";
      pass_filenames = false;
      files = "\\.(ts|tsx)$";
    };

    ui-test = {
      enable = true;
      name = "Frontend tests";
      entry = "bash -c 'cd ui && npm test'";
      pass_filenames = false;
      files = "\\.(ts|tsx)$";
    };
  };
}
