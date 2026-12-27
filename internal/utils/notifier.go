package utils

import (
	"fmt"
	"log"
	"sync"

	"github.com/fsnotify/fsnotify"
)

// FileWatcher is a struct that can watch for file changes
type FileWatcher struct {
	// mu guards watcher, count and lastCount: the watch goroutines write them while callers of
	// WasTriggered and Refresh read them.
	mu        sync.Mutex
	watcher   *fsnotify.Watcher
	files     []string
	count     int
	lastCount int
}

// NewFileWatcher creates a FileWatcher resource and runs the watch method in a separate thread
func NewFileWatcher(paths ...string) *FileWatcher {
	fw := &FileWatcher{
		files: paths,
		count: 0,
	}
	go func() {
		_ = fw.watch()
	}()
	return fw
}

// WasTriggered is true when a filechange was noticed
func (fw *FileWatcher) WasTriggered() bool {
	fw.mu.Lock()
	triggered := fw.lastCount != fw.count
	if triggered {
		fw.lastCount = fw.count
	}
	fw.mu.Unlock()
	if triggered {
		// kubernetes removes and creates a file when a mounted secret or configmap is changed
		// refresh will re-add the newly created files after they have been changed
		_ = fw.Refresh()
		return true
	}
	return false
}

// Refresh can be used to (re-)add files to the watcher (e.a. if filechanges have been noticed which might mean that
// directory contents have changed)
func (fw *FileWatcher) Refresh() (err error) {
	fw.mu.Lock()
	watcher := fw.watcher
	fw.mu.Unlock()
	if watcher == nil {
		// watch() has not created the watcher yet; it calls Refresh itself once it has.
		return nil
	}
	// Notes from fsnotify.Watcher.Add():
	// - A path can only be watched once; watching it more than once is a no-op and will not return an error.
	// - Paths that do not yet exist on the filesystem cannot be watched.
	// - A watch will be automatically removed if the watched path is deleted or renamed. T
	for _, p := range fw.files {
		err = watcher.Add(p)
		if err != nil {
			return fmt.Errorf("%q: %w", p, err)
		}
	}
	return nil
}

func (fw *FileWatcher) watch() (err error) {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return fmt.Errorf("issue %w while creating a watcher for these files: %v", err, fw.files)
	}
	defer watcher.Close()
	fw.mu.Lock()
	fw.watcher = watcher
	fw.mu.Unlock()

	go fw.watchLoop(watcher)
	if err = fw.Refresh(); err != nil {
		return err
	}

	<-make(chan struct{}) // Block forever
	return nil
}

// watchLoop is the inner function which loops until a change is noticed and then runs callBack func
func (fw *FileWatcher) watchLoop(watcher *fsnotify.Watcher) {
	for {
		select {
		case err, ok := <-watcher.Errors:
			if !ok { // Channel was closed (i.e. Watcher.Close() was called).
				return
			}
			log.Printf("ERROR: %s", err)
		case e, ok := <-watcher.Events:
			if !ok { // Channel was closed (i.e. Watcher.Close() was called).
				return
			}

			// Just print the event nicely aligned, and keep track how many
			// events we've seen.
			fw.mu.Lock()
			fw.count++
			count, lastCount := fw.count, fw.lastCount
			fw.mu.Unlock()
			log.Printf("secret notification: %3d/%3d %s", count, lastCount, e)
		}
	}
}
