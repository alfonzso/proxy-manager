# First, the named parameters.
{
  # you almost always want to depend on lib
  lib,
  pkgs,

  # these are Nixpkgs functions that your package uses
  buildGoModule,
  fetchFromGitHub,

  # more dependencies would go here...
}: # this means end of named parameters

# Now, the definition of your package.
# This should be something that produces a derivation, not
# a string or a raw attribute set or anything else.
# buildGoModule is a function that returns a derivation, so
# you want `buildGoModule ...` here, not `{ pet = ...; }` here;
# the latter is an attribute set.

let
    buildGo125Module = buildGoModule.override { go = pkgs.go_1_25; };
in

buildGo125Module rec {
  pname = "ProxyManager";
  version = "0.0.1";

  src = ./.;
  # src = fetchFromGitHub {
  #   owner = "knqyf263";
  #   repo = "pet";
  #   rev = "v${version}";
  #   hash = "sha256-Gjw1dRrgM8D3G7v6WIM2+50r4HmTXvx0Xxme2fH9TlQ=";
  # };

  # this hash is updated from the example, which seems to be out of date
  # vendorHash = "sha256-6hCgv2/8UIRHw1kCe3nLkxF23zE/7t5RDwEjSzX3pBQ=";
  vendorHash = null;

  meta = {
    description = "Proxy manager for office";
    # homepage = "https://github.com/knqyf263/pet";
    license = lib.licenses.mit;
    maintainers = with lib.maintainers; [ alfoldi ];
  };
}
