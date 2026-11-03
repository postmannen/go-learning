package main

import (
	"github.com/gogpu/gogpu"
)

func main() {
	// app := gogpu.NewApp(gogpu.DefaultConfig().
	// 	WithTitle("Hello GoGPU").
	// 	WithSize(800, 600))
	//
	// app.OnDraw(func(dc *gogpu.Context) {
	// 	dc.DrawTriangleColor(gmath.DarkGray)
	// })

	app := gogpu.NewApp(gogpu.DefaultConfig().WithAppName("My App"))

	app.SetMenu(gogpu.NewMenu().
		AddItem(gogpu.MenuItem{Title: "About My App", Role: gogpu.RoleAbout}).
		AddItem(gogpu.MenuItem{Separator: true}).
		AddItem(gogpu.MenuItem{Title: "Preferences…", Role: gogpu.RolePreferences}).
		AddItem(gogpu.MenuItem{Separator: true}).
		AddItem(gogpu.MenuItem{Title: "Quit", Role: gogpu.RoleQuit}),
	)

	if windowMenu := app.GetSystemMenu(gogpu.SystemMenuWindow); windowMenu != nil {
		windowMenu.AddItem(gogpu.MenuItem{Title: "Minimize", Role: gogpu.RoleMinimize})
		windowMenu.AddItem(gogpu.MenuItem{Title: "Close", Role: gogpu.RoleClose})
	}

	app.Run()
}
