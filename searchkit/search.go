package searchkit

import (
	"encoding/json"

	"fmt"
	"github.com/ShakePeng/toolbox/sdk"
	"github.com/egoist/mygo"

	"log"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

type engine struct{ Name, Command, URL, ID string }
type config struct {
	Folders []string
	Engines []engine
}
type app struct {
	id, title, path, msg string
	win                  *mygo.Window
	light, quit, picking bool
	saved, draft         config
	reserved             []string
	targets              map[string]string
	cache                []string
	scanned              time.Time
}

func (a *app) load(seed []byte) error {
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		return err
	}
	if err = os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	path := filepath.Join(dir, "search.json")
	var cfg config
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		err = nil
		if a.id == "web-search" {
			if len(seed) > 0 {
				err = json.Unmarshal(seed, &cfg.Engines)
			}
		} else if len(seed) > 0 {
			err = json.Unmarshal(seed, &cfg.Folders)
		}
	} else if err == nil {
		err = json.Unmarshal(data, &cfg)
	}
	if err != nil {
		return err
	}
	for i, e := range cfg.Engines {
		if e.ID != "" {
			continue
		}
		cfg.Engines[i].ID = sdk.NewTraceID()
		for _, preset := range a.webSearchPresets() {
			if e.URL == preset.URL {
				cfg.Engines[i].ID = preset.ID
				break
			}
		}
	}
	a.saved = cfg
	a.path = path
	return nil
}

func (a *app) save() error {
	data, err := json.Marshal(a.draft)
	if err != nil {
		return err
	}
	if err = os.WriteFile(a.path+".tmp", data, 0600); err != nil {
		return err
	}
	if err = os.Rename(a.path+".tmp", a.path); err != nil {
		return err
	}
	a.saved = config{slices.Clone(a.draft.Folders), slices.Clone(a.draft.Engines)}
	a.scanned = time.Time{}
	a.targets = nil
	return nil
}
func validURL(raw string) bool {
	u, err := url.Parse(strings.ReplaceAll(raw, "%s", "query"))
	return err == nil && u.Host != "" && (u.Scheme == "https" || u.Scheme == "http") && strings.Contains(raw, "%s")
}
func scan(folders []string, git bool) ([]string, error) {
	var paths []string
	var last error
	for _, root := range folders {
		entries, err := os.ReadDir(root)
		if err != nil {
			last = err
			continue
		}
		for _, e := range entries {
			if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
				continue
			}
			path := filepath.Join(root, e.Name())
			if git {
				if _, err := os.Stat(filepath.Join(path, ".git")); err != nil {
					continue
				}
			}
			paths = append(paths, path)
			if len(paths) >= 2000 {
				return paths, nil
			}
		}
	}
	if len(paths) == 0 {
		return nil, last
	}
	return paths, nil
}
func (a *app) search(q string, cfg config) (r sdk.Reply) {
	targets := map[string]string{}
	add := func(title, sub, path string) {
		token := sdk.NewTraceID()
		targets[token] = path
		r.Results = append(r.Results, sdk.SearchResult{ID: token, Title: title, Subtitle: sub})
	}
	if a.id == "web-search" {
		prefix, text, split := strings.Cut(q, " ")
		byKey := split && slices.ContainsFunc(cfg.Engines, func(e engine) bool { return strings.EqualFold(prefix, e.Command) })
		if byKey {
			q = text
		}
		for _, e := range cfg.Engines {
			if e.Command == "" || byKey && !strings.EqualFold(prefix, e.Command) || !validURL(e.URL) {
				continue
			}
			dest := ""
			if q != "" {
				dest = strings.ReplaceAll(e.URL, "%s", url.QueryEscape(q))
			}
			add("用"+e.Name+"搜索 "+q, e.Command, dest)
		}
	} else {
		if time.Since(a.scanned) > 10*time.Second {
			paths, err := scan(cfg.Folders, a.id == "fork")
			if err != nil {
				r.Error = err.Error()
				return
			}
			a.cache = paths
			a.scanned = time.Now()
		}
		words := strings.Fields(strings.ToLower(q))
		for _, path := range a.cache {
			name := strings.ToLower(filepath.Base(path))
			if slices.ContainsFunc(words, func(w string) bool { return !strings.Contains(name, w) }) {
				continue
			}
			add(filepath.Base(path), path, path)
		}
		slices.SortStableFunc(r.Results, func(x, y sdk.SearchResult) int {
			score := func(t string) int {
				t = strings.ToLower(t)
				if t == strings.ToLower(q) {
					return 0
				}
				if strings.HasPrefix(t, strings.ToLower(q)) {
					return 1
				}
				return 2
			}
			return score(x.Title) - score(y.Title)
		})
	}
	if len(r.Results) == 0 && (a.id != "web-search" && len(cfg.Folders) == 0 || a.id == "web-search" && len(cfg.Engines) == 0) {
		add("打开"+a.title+"设置", "请先完成配置", "")
	}
	a.targets = targets
	return
}
func Run(id, title string) {
	name := "Toolbox " + id
	if os.Getenv("TOOLBOX_PLUGIN_MODE") == "dev" {
		name += " Dev"
	}
	mygo.App.SetName(name)
	mygo.App.SetActivationPolicy(mygo.ActivationPolicyAccessory)
	a := &app{id: id, title: title}
	mygo.App.OnWindowAllClosed(func() {})
	mygo.App.WhenReady(func() {
		go func() {
			err := sdk.Serve(os.Stdin, os.Stdout, func(c sdk.Command) (r sdk.Reply) {
				defer c.Recover(&r)
				if a.path == "" {
					if err := a.load(c.Data); err != nil {
						r.Error = err.Error()
						return
					}
				}
				var snapshot app
				var path string
				mygo.RunOnMain(func() {
					defer c.Recover(&r)
					if c.Action != "status" {
						a.light = c.Light
					}
					switch c.Action {
					case "search":
						snapshot = *a
					case "execute":
						var ok bool
						if len(c.Args) == 1 {
							path, ok = a.targets[c.Args[0]]
						}
						if !ok {
							r.Error = "结果已过期，请重新搜索"
						} else if path == "" {
							a.settings()
						}
					case "open", "settings":
						a.reserved = c.Args
						a.settings()
					case "theme":
						if a.win != nil {
							a.win.Invalidate()
						}
					}
					if a.win != nil {
						r.Visible = a.win.IsVisible()
					}
					r.Busy = a.picking
					if id == "web-search" {
						r.Aliases = []string{}
					}
					for _, e := range a.saved.Engines {
						if e.Command != "" && validURL(e.URL) {
							r.Aliases = append(r.Aliases, e.Command)
						}
					}
				})
				if r.Error != "" {
					return
				}
				if c.Action == "search" && len(c.Args) == 1 {
					r = snapshot.search(c.Args[0], snapshot.saved)
					mygo.RunOnMain(func() {
						if slices.Equal(a.saved.Folders, snapshot.saved.Folders) && slices.Equal(a.saved.Engines, snapshot.saved.Engines) {
							a.targets = snapshot.targets
							a.scanned = snapshot.scanned
							a.cache = snapshot.cache
						}
					})
				}
				if path != "" {
					var err error
					if id == "web-search" {
						err = mygo.Shell.OpenExternal(path)
					} else {
						err = launch(id, path)
					}
					if err != nil {
						r.Error = fmt.Sprintf("打开失败：%v", err)
					}
				}
				return
			})
			if err != nil {
				log.Print(err)
			}
			mygo.RunOnMain(func() { a.quit = true; mygo.App.Quit() })
		}()
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
