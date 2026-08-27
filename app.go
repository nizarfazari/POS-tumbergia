package main

import (
	"context"
	"fmt"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type App struct{}

func NewApp() *App {
	return &App{}
}

func (a *App) startup(ctx context.Context) {
	runtime.LogInfo(ctx, "POS Tumbergia desktop app started")
}

func (a *App) domReady(ctx context.Context) {
	runtime.LogInfo(ctx, "Frontend DOM ready")
}

func (a *App) beforeClose(ctx context.Context) (prevent bool) {
	dialog, err := runtime.MessageDialog(ctx, runtime.MessageDialogOptions{
		Type:    runtime.QuestionDialog,
		Title:   "Keluar",
		Message: "Yakin ingin keluar dari aplikasi?",
	})

	if err != nil {
		fmt.Printf("Dialog error: %v\n", err)
		return false
	}

	return dialog != "Yes"
}

func (a *App) shutdown(ctx context.Context) {
	runtime.LogInfo(ctx, "POS Tumbergia shutting down")
}
