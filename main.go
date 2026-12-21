package main
import("embed";"io/fs";"log";"github.com/wailsapp/wails/v2";"github.com/wailsapp/wails/v2/pkg/options";"github.com/wailsapp/wails/v2/pkg/options/assetserver")
//go:embed all:frontend
var embedded embed.FS
func main(){assets,err:=fs.Sub(embedded,"frontend");if err!=nil{log.Fatal(err)};app,err:=NewApp();if err!=nil{log.Fatal(err)};defer app.Close();if err=wails.Run(&options.App{Title:"FCPa — Fast Calculate Pay",Width:1280,Height:820,MinWidth:1000,MinHeight:680,AssetServer:&assetserver.Options{Assets:assets},OnStartup:app.startup,Bind:[]interface{}{app},BackgroundColour:&options.RGBA{R:15,G:19,B:27,A:1}});err!=nil{log.Fatal(err)}}
