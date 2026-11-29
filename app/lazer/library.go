package lazer

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/wieku/danser-go/framework/files"
)

type Library struct {
	Sets    []Set
	Skins   []Skin
	Replays []Replay
	byMD5   map[string]*Chart
}

type Set struct {
	OnlineID int64
	ID       string
	Files    []NamedFile
	Charts   []Chart
	data     string
	media    *files.FileMap
}

type NamedFile struct{ Name, Hash string }

type Chart struct {
	SHA256, MD5, Mode, Artist, ArtistUnicode, Title, TitleUnicode, Author, Difficulty, Audio, Background string
	OnlineID, PreviewTime                                                                                int64
	Length, BPM, Stars, CS, AR, OD, HP                                                                   float64
	set                                                                                                  *Set
}

type Skin struct {
	ID, Name, Creator, Hash, InstantiationInfo string
	Files                                      []NamedFile
	data                                       string
}

type Replay struct {
	File                         NamedFile
	Mode, MD5, Title, Difficulty string
	Date                         time.Time
	data                         string
}

var libraryCache struct {
	sync.Mutex
	data, install string
	modified      time.Time
	size          int64
	value         *Library
}

func Open(data, install string) (*Library, error) {
	if data == "" {
		return nil, nil
	}
	if install == "" {
		return nil, fmt.Errorf("could not locate the osu!lazer application for %s", data)
	}
	db := filepath.Join(data, "client.realm")
	info, err := os.Stat(db)
	if err != nil {
		return nil, err
	}
	libraryCache.Lock()
	defer libraryCache.Unlock()
	if libraryCache.value != nil && libraryCache.data == data && libraryCache.install == install &&
		libraryCache.modified.Equal(info.ModTime()) && libraryCache.size == info.Size() {
		return libraryCache.value, nil
	}
	if _, err := bridgePath(); err != nil {
		return nil, err
	}
	executable, err := os.Executable()
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, executable, workerFlag, install, db)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	dataJSON, err := cmd.Output()
	if err != nil {
		if stderr.Len() > 0 {
			return nil, fmt.Errorf("read osu!lazer library: %s", strings.TrimSpace(stderr.String()))
		}
		return nil, fmt.Errorf("read osu!lazer library: %w", err)
	}
	var lib Library
	if err := json.Unmarshal(dataJSON, &lib); err != nil {
		return nil, fmt.Errorf("decode osu!lazer library: %w", err)
	}
	lib.index(data)
	libraryCache.data, libraryCache.install = data, install
	libraryCache.modified, libraryCache.size = info.ModTime(), info.Size()
	libraryCache.value = &lib
	return &lib, nil
}

func Forget() {
	libraryCache.Lock()
	defer libraryCache.Unlock()
	libraryCache.value = nil
}

func bridgePath() (string, error) {
	executable, err := os.Executable()
	if err != nil {
		return "", err
	}
	path := filepath.Join(filepath.Dir(executable), "Danser.Lazer.Library.dll")
	if !isFile(path) {
		return "", fmt.Errorf("lazer library reader is missing: %s", path)
	}
	return path, nil
}

func (l *Library) index(data string) {
	l.byMD5 = make(map[string]*Chart)
	for i := range l.Sets {
		set := &l.Sets[i]
		set.data, set.media = data, fileMap(data, set.Files)
		for j := range set.Charts {
			chart := &set.Charts[j]
			chart.set = set
			key := strings.ToLower(chart.MD5)
			if len(key) == 32 && chart.Path() != "" {
				if _, exists := l.byMD5[key]; !exists {
					l.byMD5[key] = chart
				}
			}
		}
	}
	for i := range l.Skins {
		l.Skins[i].data = data
	}
	for i := range l.Replays {
		l.Replays[i].data = data
	}
}

func (l *Library) Chart(md5 string) *Chart {
	if l == nil {
		return nil
	}
	return l.byMD5[strings.ToLower(md5)]
}

func (l *Library) Charts(mode string) []*Chart {
	if l == nil {
		return nil
	}
	charts := make([]*Chart, 0, len(l.byMD5))
	for _, chart := range l.byMD5 {
		if chart.Mode == mode {
			charts = append(charts, chart)
		}
	}
	return charts
}

func (l *Library) Skin(id string) *Skin {
	if l != nil {
		for i := range l.Skins {
			if strings.EqualFold(l.Skins[i].ID, id) {
				return &l.Skins[i]
			}
		}
	}
	return nil
}

func (c *Chart) SetID() int64          { return c.set.OnlineID }
func (c *Chart) SetKey() string        { return "lazer:" + c.set.ID }
func (c *Chart) Path() string          { return assetPath(c.set.data, c.SHA256) }
func (c *Chart) Media() *files.FileMap { return c.set.media }
func (s Skin) Media() *files.FileMap   { return fileMap(s.data, s.Files) }
func (r Replay) Path() string          { return assetPath(r.data, r.File.Hash) }

func assetPath(data, hash string) string {
	if len(hash) != 64 {
		return ""
	}
	if _, err := hex.DecodeString(hash); err != nil {
		return ""
	}
	hash = strings.ToLower(hash)
	return filepath.Join(data, "files", hash[:1], hash[:2], hash)
}

func fileMap(data string, entries []NamedFile) *files.FileMap {
	paths := make(map[string]string, len(entries))
	for _, entry := range entries {
		if path := assetPath(data, entry.Hash); path != "" {
			paths[entry.Name] = path
		}
	}
	return files.NewNamedFileMap(paths)
}
