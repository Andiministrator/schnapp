// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"errors"
	"fmt"

	"github.com/Andiministrator/schnapp/internal/i18n"
	"github.com/Andiministrator/schnapp/internal/library"
)

// AblageGrund ist der übersetzte Grund, aus dem [library] folder nicht erlaubt ist (F-1749): der wahre, nicht die
// Aufzählung aller Verbote. Ein Satzteil, der nach einem Doppelpunkt steht; ohne bekannten Grund die Aufzählung.
func AblageGrund(err error) string {
	switch {
	case errors.Is(err, library.ErrAblageSymlink):
		return i18n.T("it is a symbolic link, or lies under one, whose target cannot be reached")
	case errors.Is(err, library.ErrAblageRelativ):
		return i18n.T("it is not an absolute path and does not start with ~/")
	case errors.Is(err, library.ErrAblageHeim):
		return i18n.T("it is your home folder or a folder above it")
	case errors.Is(err, library.ErrAblageEigen):
		return i18n.T("it lies in one of Schnapp's own folders or in the trash, or contains one of them")
	case errors.Is(err, library.ErrAblageSandbox):
		return i18n.T("it is not shared with the Flatpak sandbox for writing; create it and share it, for example with flatpak override --user --filesystem=FOLDER")
	}
	return i18n.T("not your home folder or a folder above it, not one of Schnapp's own folders, not the trash")
}

// AblageText ist der ganze Satz für Kommandozeile, Benachrichtigung und Editor (ADR-0016 Nachtrag 13, F-1749).
func AblageText(err error) string {
	return fmt.Sprintf(i18n.T("The library folder set in settings.ini ([library] folder) is not allowed: %s."), AblageGrund(err))
}
