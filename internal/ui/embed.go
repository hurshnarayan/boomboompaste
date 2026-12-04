package ui

import "embed"

//go:embed index.html styles.css app.js fonts/*
var Assets embed.FS
