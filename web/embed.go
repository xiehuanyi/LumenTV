package web

import "embed"

//go:embed index.html style.css app.js sponsors
var Assets embed.FS
