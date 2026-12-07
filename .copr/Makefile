# SPDX-License-Identifier: GPL-3.0-or-later
# COPR, Quelltyp SCM, Methode „make srpm“ (ADR-0075 Nachtrag 3): COPR ruft
#   make -f .copr/Makefile srpm outdir=<ordner> spec=<spec>
# im Wurzelordner des Klons auf, als root in einem Fedora-Chroot mit Netz.
srpm:
	dnf -y install golang rpm-build curl tar gzip
	sh packaging/copr/srpm.sh "$(outdir)"
