package main

import (
	"embed"
	"fmt"
	"log"

	"atenea/backend"
	"atenea/backend/database"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	app := NewApp()

	// Instancia el BackendManager para separar y facilitar la comunicacion entre el back y el front
	db, err := database.NewSqliteDB()
	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	err = database.InitSchema(db)
	if err != nil {
		fmt.Print(err)
	}

	BackendManager := backend.NewBackendManager(db)

	err = wails.Run(&options.App{
		Title:     "Atenea",
		Width:     1024,
		Height:    768,
		MinWidth:  1024,
		MinHeight: 768,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 27, G: 38, B: 54, A: 1},
		OnStartup:        app.startup,

		// Le indica a Wails que Struct deben de quedar expuestos para utilizar en el front
		// Se exponen los servicios directamente porque Wails no expone
		// los métodos de structs anidados dentro de BackendManager.
		Bind: []interface{}{
			app,
			BackendManager.Login,
			BackendManager.Inscription,
			BackendManager.Update,
			BackendManager.Withdraw,
			BackendManager.Obtain,
			BackendManager.ObtainGrade,
			BackendManager.Statistics,
		},
	})

	if err != nil {
		println("Error:", err.Error())
	}
}
