# let
#   pkgs = import <nixpkgs> {
#     overlays = [
#       (self: super: {
#         # make pkgs.go point to the specific go implementation available in this nixpkgs
#         go = super.go_1_25;
#         # optional: also alias the versioned name if you like
#         # go_1_24 = super.go_1_24_5;
#       })
#     ];
#   };
# in
# pkgs.callPackage ./package.nix { }


# let
#   # You could also pin Nixpkgs to a specific version here; that is not the
#   # subject of today's lesson.
#
#   nixpkgs = { url = "github:nixos/nixpkgs/nixos-unstable"; };
#   # pkgs = import <nixpkgs> { };
#   pkgs = import nixpkgs { };
#   # This empty attribute set is for parameters to Nixpkgs one might wish
#   # to configure.
# in
# pkgs.callPackage ./package.nix { }
# # And this empty attribute set is for providing dependencies or configuration
# # parameters to your package file that aren't automatically selected from
# # Nixpkgs. This callPackage call is kinda the same thing as writing:
# #     import ./package.nix {
# #       inherit (pkgs) lib buildGoModule fetchFromGitHub;
# #     }
# # but it automatically injects the named dependencies.

let
  pkgs = import (builtins.fetchTarball {
    # unstable moving branch:
    url = "https://github.com/NixOS/nixpkgs/archive/nixos-unstable.tar.gz";
    # better: pin to a commit:
    # url = "https://github.com/NixOS/nixpkgs/archive/<COMMIT_SHA>.tar.gz";
    # sha256 = "<put sha256 here if you pin>";
  }) { };
in
pkgs.callPackage ./package.nix { }


