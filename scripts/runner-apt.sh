#!/bin/sh
# Install lab dependencies on disposable Ubuntu runners. Only the distribution
# archive is needed. Leave host configuration and APT authentication unchanged.
set -eu
test "${RUNNER_ENVIRONMENT:-}" = github-hosted
test "${RUNNER_OS:-}" = Linux
case "${1:-}" in
  desktop) set -- dbus-daemon dconf-cli dconf-service dconf-gsettings-backend libglib2.0-bin gsettings-desktop-schemas ;;
  packaging) set -- rpm msitools wixl squashfs-tools libarchive-tools zstd ;;
  *) exit 2 ;;
esac
sources=/etc/apt/sources.list.d/ubuntu.sources
if [ ! -s "$sources" ]; then
  sources=/etc/apt/sources.list
  grep -Eq '^deb .*ubuntu' "$sources"
fi
ubuntu_apt() {
  sudo /usr/bin/apt-get -o "Dir::Etc::sourcelist=$sources" -o Dir::Etc::sourceparts=- \
    -o Acquire::Retries=3 -o APT::Update::Error-Mode=any "$@"
}
ubuntu_apt update
ubuntu_apt install -y --no-install-recommends "$@"
