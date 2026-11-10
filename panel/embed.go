// Package panel embebe el panel de control compilado (panel/dist) en el binario de Go.
package panel

import "embed"

// FS contiene la app React compilada; si aún no se compiló solo trae .gitkeep.
//
//go:embed all:dist
var FS embed.FS
