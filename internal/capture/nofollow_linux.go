// SPDX-License-Identifier: GPL-3.0-or-later

package capture

import "syscall"

// nofollow verhindert, dass das Öffnen der Portal-Datei einem Symlink folgt.
const nofollow = syscall.O_NOFOLLOW
