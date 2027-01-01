# Turns Ubuntu's base system into what the lessons need, as root inside of it. The date pins the version of every package. What it prints on
# its output is for the app: "step <what>", and apt's own lines about how far it is. The exit code 10 says that something could not be
# downloaded.
set -eu
export DEBIAN_FRONTEND=noninteractive LC_ALL=C.UTF-8
at=20261230T000000Z
fetch() { apt-get -q -o APT::Update::Error-Mode=any -o Acquire::Retries=3 "$@" >&2 || exit 10; }
install() {
	apt-get -q -y --no-install-recommends -o Acquire::Retries=3 --download-only "$@" -o APT::Status-Fd=3 3>&1 >&2 || exit 10
	apt-get -q -y --no-install-recommends "$@" -o APT::Status-Fd=3 3>&1 >&2
}
echo step lists
fetch update # apt needs the certificates before it can use the snapshots
install install ca-certificates
fetch update --snapshot "$at"
echo step packages
# The lessons' own compiler and tools, then what a terminal of the learner needs, then what keeps a program within its limits.
install install --snapshot "$at" g++ make cmake gdb git curl \
	sudo nano less bash-completion \
	systemd systemd-sysv dbus-user-session libpam-systemd
echo step end
apt-get clean
# Packages that a lesson has them install come from the lists of today.
apt-get -q update >&2 || true
id learner >/dev/null 2>&1 || useradd -m -s /bin/bash learner
echo 'learner ALL=(ALL) NOPASSWD:ALL' > /etc/sudoers.d/learner
# Nothing of Windows can be seen from inside, so that a mistake in a program stays here.
cat > /etc/wsl.conf <<'C'
[user]
default=learner
[boot]
systemd=true
[automount]
enabled=false
[interop]
enabled=false
appendWindowsPath=false
C
mkdir -p /opt/lessons
