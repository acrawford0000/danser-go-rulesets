package skin

import (
	"database/sql"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	_ "github.com/mattn/go-sqlite3"
	"github.com/wieku/danser-go/app/settings"
)

// LazerBeatmapStatus reads lazer's optional local metadata cache. The hash
// ensures an edited map never inherits the status of a different revision.
func LazerBeatmapStatus(md5 string) string {
	path := settings.General.LazerDataDir
	if path == "" {
		if config, err := os.UserConfigDir(); err == nil {
			path = filepath.Join(config, "osu")
		}
	}
	filename, err := filepath.Abs(filepath.Join(path, "online.db"))
	if path == "" || err != nil || md5 == "" {
		return "Unknown"
	}
	if _, err = os.Stat(filename); err != nil {
		return "Unknown"
	}
	uri := url.URL{Scheme: "file", Path: filepath.ToSlash(filename), RawQuery: "mode=ro&_query_only=1&_busy_timeout=250"}
	if !strings.HasPrefix(uri.Path, "/") {
		uri.Path = "/" + uri.Path
	}
	db, err := sql.Open("sqlite3", uri.String())
	if err != nil {
		return "Unknown"
	}
	defer db.Close()

	var code int
	if err = db.QueryRow("SELECT approved FROM osu_beatmaps WHERE checksum = ? COLLATE NOCASE LIMIT 1", md5).Scan(&code); err != nil {
		return "Unknown"
	}
	switch code {
	case -4:
		return "Locally Modified"
	case -2:
		return "Graveyard"
	case -1:
		return "WIP"
	case 0:
		return "Pending"
	case 1:
		return "Ranked"
	case 2:
		return "Approved"
	case 3:
		return "Qualified"
	case 4:
		return "Loved"
	default:
		return "Unknown"
	}
}

func LazerInstallDir() string {
	if settings.General.LazerInstallDir != "" {
		return settings.General.LazerInstallDir
	}
	if runtime.GOOS == "windows" {
		if local := os.Getenv("LOCALAPPDATA"); local != "" {
			return filepath.Join(local, "osulazer", "current")
		}
	}
	return ""
}
