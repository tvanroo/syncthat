package sync

import (
	"context"
	"log"
	"os"
	"path/filepath"
	"time"
)

// Watcher monitors filesystem paths for changes using OS-native events
// (inotify on Linux, FSEvents on macOS, ReadDirectoryChangesW on Windows).
// Events are coalesced with a debounce window to avoid duplicate processing.
type Watcher struct {
	debounce time.Duration
	// watcher *fsnotify.Watcher // TODO: uncomment after adding fsnotify dep
}

// NewWatcher creates a filesystem watcher with the given debounce duration.
func NewWatcher(debounce time.Duration) (*Watcher, error) {
	// TODO: implement
	// w, err := fsnotify.NewWatcher()
	return &Watcher{
		debounce: debounce,
	}, nil
}

// Watch starts watching the given directory tree and emits FileEvents
// on the returned channel. Subdirectories are watched recursively.
func (w *Watcher) Watch(ctx context.Context, root string) (<-chan FileEvent, error) {
	out := make(chan FileEvent, 1000)

	// Walk the directory tree and add all directories to the watcher.
	_ = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			// TODO: w.watcher.Add(path)
			_ = path
		}
		return nil
	})

	go w.eventLoop(ctx, out)
	return out, nil
}

func (w *Watcher) eventLoop(ctx context.Context, out chan<- FileEvent) {
	defer close(out)

	// Debounce map: path → timer
	pending := make(map[string]*time.Timer)

	// TODO: implement using fsnotify event channel
	// for {
	//     select {
	//     case <-ctx.Done():
	//         return
	//     case event := <-w.watcher.Events:
	//         // Coalesce rapid events on the same path
	//         if t, ok := pending[event.Name]; ok {
	//             t.Stop()
	//         }
	//         pending[event.Name] = time.AfterFunc(w.debounce, func() {
	//             info, err := os.Stat(event.Name)
	//             deleted := os.IsNotExist(err)
	//             fe := FileEvent{
	//                 Path:    event.Name,
	//                 Deleted: deleted,
	//             }
	//             if !deleted && err == nil {
	//                 fe.Size = info.Size()
	//                 fe.ModTime = info.ModTime().UnixNano()
	//             }
	//             out <- fe
	//             delete(pending, event.Name)
	//         })
	//     case err := <-w.watcher.Errors:
	//         log.Printf("watcher error: %v", err)
	//     }
	// }
	_ = pending
	_ = ctx
	log.Println("watcher event loop placeholder - fsnotify not yet wired")
}

// Close stops the watcher and releases resources.
func (w *Watcher) Close() error {
	// TODO: return w.watcher.Close()
	return nil
}
