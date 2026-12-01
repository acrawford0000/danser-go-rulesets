package settings

import (
	"cmp"
	"os"
	"path/filepath"

	"github.com/wieku/danser-go/app/lazer"
	"github.com/wieku/danser-go/framework/env"
)

var General = initGeneral()

func initGeneral() *general {
	return &general{
		DiscordPresenceOn: true,
		UnpackOszFiles:    true,
		VerboseImportLogs: false,
	}
}

type general struct {
	// Directory that contains osu! songs
	OsuSongsDir string `long:"true" label:"osu!stable Songs directory" path:"Select the Songs directory" tooltip:"Leave blank for automatic discovery. You can also choose a standalone Songs folder."`

	// Directory that contains osu! skins
	OsuSkinsDir string `long:"true" label:"osu!stable Skins directory" path:"Select osu!stable Skins directory" tooltip:"Leave blank for automatic discovery."`

	LazerDataDir    string `long:"true" label:"osu!lazer folder" path:"Select the osu!lazer data folder (contains client.realm)" tooltip:"Leave blank to use the detected osu!lazer library. Includes beatmaps, skins, and local replays."`
	LazerInstallDir string `long:"true" label:"osu!lazer application folder (optional)" path:"Select the osu!lazer application folder" tooltip:"Use this only if Danser cannot locate the installed osu!lazer application."`

	// Directory that contains osu! replays
	OsuReplaysDir string `long:"true" label:"osu!stable Replays directory" path:"Select osu!stable Replays directory" tooltip:"Leave blank for automatic discovery."`

	// Whether discord should show that danser is on
	DiscordPresenceOn bool `label:"Discord Rich Presence"`

	// Whether danser should unpack .osz files in Songs folder, osu! may complain about it
	UnpackOszFiles bool

	// Whether import details should be shown. If false, only failures will be logged.
	VerboseImportLogs bool
}

func (g *general) GetSongsDir() string {
	if path := generalPath(g.OsuSongsDir); path != "" {
		return path
	}
	return detectedStable().songs
}

func (g *general) GetSkinsDir() string {
	if path := generalPath(g.OsuSkinsDir); path != "" {
		return path
	}
	return cmp.Or(g.siblingOfSongs("Skins"), detectedStable().skins)
}

func (g *general) GetReplaysDir() string {
	if path := generalPath(g.OsuReplaysDir); path != "" {
		return path
	}
	return cmp.Or(g.siblingOfSongs("Replays"), detectedStable().replays)
}

func (g *general) siblingOfSongs(name string) string {
	if songs := generalPath(g.OsuSongsDir); songs != "" {
		return existingDirectory(filepath.Join(filepath.Dir(songs), name))
	}
	return ""
}

func generalPath(path string) string {
	if path == "" || filepath.IsAbs(path) {
		return path
	}
	return filepath.Join(env.DataDir(), path)
}

func (g *general) HasStableSongs() bool {
	return existingDirectory(g.GetSongsDir()) != ""
}

func (g *general) GetLazerDataDir() (string, error) {
	return lazer.DataDir(generalPath(g.LazerDataDir), "")
}

func (g *general) GetLazerInstallDir() string {
	data, _ := g.GetLazerDataDir()
	return lazer.InstallDir(generalPath(g.LazerDataDir), generalPath(g.LazerInstallDir), data, "")
}

func (g *general) LazerLibrary() (*lazer.Library, error) {
	data, err := g.GetLazerDataDir()
	if err != nil || data == "" {
		return nil, err
	}
	return lazer.Open(data, g.GetLazerInstallDir())
}

func existingDirectory(path string) string {
	if info, err := os.Stat(path); err == nil && info.IsDir() {
		return path
	}
	return ""
}
