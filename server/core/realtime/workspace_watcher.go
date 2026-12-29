package realtime

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/websocket/v2"
)

type watchControlMessage struct {
	Type string `json:"type"`
	Root string `json:"root"`
}

type workspaceChangedEvent struct {
	Type string `json:"type"`
	Root string `json:"root"`
}

// WorkspaceHub tracks active project roots watched by connected WebSocket clients
// and broadcasts workspace:changed events only for actively viewed projects.
type WorkspaceHub struct {
	mu        sync.Mutex
	clients   map[*websocket.Conn]string
	roots     map[string]map[*websocket.Conn]struct{}
	snapshots map[string]string
	started   bool
}

// DefaultWorkspaceHub is the shared singleton hub for /ws/workspace.
var DefaultWorkspaceHub = NewWorkspaceHub()

// NewWorkspaceHub creates a WorkspaceHub instance.
func NewWorkspaceHub() *WorkspaceHub {
	return &WorkspaceHub{
		clients:   make(map[*websocket.Conn]string),
		roots:     make(map[string]map[*websocket.Conn]struct{}),
		snapshots: make(map[string]string),
	}
}

// Start launches the background polling worker once. It only inspects roots
// that currently have at least one connected client watching them.
func (h *WorkspaceHub) Start() {
	h.mu.Lock()
	if h.started {
		h.mu.Unlock()
		return
	}
	h.started = true
	h.mu.Unlock()

	go func() {
		ticker := time.NewTicker(1500 * time.Millisecond)
		defer ticker.Stop()
		for range ticker.C {
			h.pollActiveRoots()
		}
	}()
}

// SetClientRoot subscribes a WebSocket client to watch a specific project root,
// automatically unsubscribing from its previous root.
func (h *WorkspaceHub) SetClientRoot(conn *websocket.Conn, rawRoot string) {
	cleanRoot := normalizeRoot(rawRoot)
	h.mu.Lock()
	defer h.mu.Unlock()

	if prev, ok := h.clients[conn]; ok && prev != "" && prev != cleanRoot {
		if set, exists := h.roots[prev]; exists {
			delete(set, conn)
			if len(set) == 0 {
				delete(h.roots, prev)
				delete(h.snapshots, prev)
			}
		}
	}

	if cleanRoot == "" {
		h.clients[conn] = ""
		return
	}

	h.clients[conn] = cleanRoot
	if _, exists := h.roots[cleanRoot]; !exists {
		h.roots[cleanRoot] = make(map[*websocket.Conn]struct{})
		h.snapshots[cleanRoot] = computeTreeFingerprint(cleanRoot)
	}
	h.roots[cleanRoot][conn] = struct{}{}
}

// RemoveClient unsubscribes a disconnected client and stops watching any root with 0 remaining viewers.
func (h *WorkspaceHub) RemoveClient(conn *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()

	prev, ok := h.clients[conn]
	if ok {
		delete(h.clients, conn)
		if prev != "" {
			if set, exists := h.roots[prev]; exists {
				delete(set, conn)
				if len(set) == 0 {
					delete(h.roots, prev)
					delete(h.snapshots, prev)
				}
			}
		}
	}
}

// NotifyChanged immediately broadcasts workspace:changed to clients watching rootPath.
func (h *WorkspaceHub) NotifyChanged(rootPath string) {
	cleanRoot := normalizeRoot(rootPath)
	if cleanRoot == "" {
		return
	}

	h.mu.Lock()
	set, exists := h.roots[cleanRoot]
	if !exists || len(set) == 0 {
		h.mu.Unlock()
		return
	}
	h.snapshots[cleanRoot] = computeTreeFingerprint(cleanRoot)
	targets := make([]*websocket.Conn, 0, len(set))
	for conn := range set {
		targets = append(targets, conn)
	}
	h.mu.Unlock()

	h.broadcast(cleanRoot, targets)
}

func (h *WorkspaceHub) pollActiveRoots() {
	h.mu.Lock()
	active := make([]string, 0, len(h.roots))
	for root, set := range h.roots {
		if len(set) > 0 {
			active = append(active, root)
		}
	}
	h.mu.Unlock()

	for _, root := range active {
		fp := computeTreeFingerprint(root)
		h.mu.Lock()
		set, exists := h.roots[root]
		if !exists || len(set) == 0 {
			h.mu.Unlock()
			continue
		}
		prev := h.snapshots[root]
		if fp == prev {
			h.mu.Unlock()
			continue
		}
		h.snapshots[root] = fp
		targets := make([]*websocket.Conn, 0, len(set))
		for conn := range set {
			targets = append(targets, conn)
		}
		h.mu.Unlock()

		h.broadcast(root, targets)
	}
}

func (h *WorkspaceHub) broadcast(root string, targets []*websocket.Conn) {
	if len(targets) == 0 {
		return
	}
	payload, err := json.Marshal(workspaceChangedEvent{
		Type: "workspace:changed",
		Root: root,
	})
	if err != nil {
		return
	}
	for _, conn := range targets {
		if writeErr := conn.WriteMessage(websocket.TextMessage, payload); writeErr != nil {
			h.RemoveClient(conn)
		}
	}
}

// NotifyWorkspaceChanged notifies DefaultWorkspaceHub that files inside rootPath changed.
func NotifyWorkspaceChanged(rootPath string) {
	DefaultWorkspaceHub.NotifyChanged(rootPath)
}

// WorkspaceWebSocketHandler handles /ws/workspace connections for active-project file change events.
func WorkspaceWebSocketHandler(hub *WorkspaceHub) fiber.Handler {
	if hub == nil {
		hub = DefaultWorkspaceHub
	}
	hub.Start()

	return websocket.New(func(c *websocket.Conn) {
		defer hub.RemoveClient(c)
		if initialRoot := c.Query("root"); strings.TrimSpace(initialRoot) != "" {
			hub.SetClientRoot(c, initialRoot)
		}

		for {
			_, raw, err := c.ReadMessage()
			if err != nil {
				break
			}
			var msg watchControlMessage
			if jsonErr := json.Unmarshal(raw, &msg); jsonErr != nil {
				continue
			}
			if msg.Type == "watch" {
				hub.SetClientRoot(c, msg.Root)
			}
		}
	})
}

func normalizeRoot(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	return filepath.Clean(trimmed)
}

func computeTreeFingerprint(root string) string {
	hasher := sha256.New()
	_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		name := d.Name()
		if d.IsDir() {
			if name == ".git" || name == "node_modules" || name == "dist" || name == "bin" || name == "storage" {
				return filepath.SkipDir
			}
		} else if name == ".DS_Store" {
			return nil
		}

		rel, relErr := filepath.Rel(root, path)
		if relErr != nil {
			return nil
		}
		info, infoErr := d.Info()
		if infoErr != nil {
			_, _ = fmt.Fprintf(hasher, "%s|%v\n", rel, d.IsDir())
			return nil
		}
		_, _ = fmt.Fprintf(hasher, "%s|%v|%d|%d\n", rel, d.IsDir(), info.Size(), info.ModTime().UnixNano())
		return nil
	})
	return hex.EncodeToString(hasher.Sum(nil))
}
