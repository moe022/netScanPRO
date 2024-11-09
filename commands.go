package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func CreateCommandList() *fyne.Container {
	return container.NewVBox(
		widget.NewButton("port_scan", func() {
			UpdateOptions("port_scan")
		}),
		widget.NewButton("nse_remote-access", func() {
			UpdateOptions("nse_remote-access")
		}),
		widget.NewButton("nse_ssl", func() {
			UpdateOptions("nse_ssl")
		}),
		widget.NewButton("nse_Http-Services", func() {
			UpdateOptions("nse_Http-Services")
		}),
		widget.NewButton("os detection", func() {
			UpdateOptions("os_detection")
		}),
		widget.NewButton("nse_databases", func() {
			UpdateOptions("nse_databases")
		}),
		widget.NewButton("nse_http-cve", func() {
			UpdateOptions("nse_http-cve")
		}),
		widget.NewButton("nse_vuln-scanners", func() {
			UpdateOptions("nse_vuln-scanners")
		}),
		widget.NewButton("host_discovery", func() {
			UpdateOptions("host_discovery")
		}),
	)
}
