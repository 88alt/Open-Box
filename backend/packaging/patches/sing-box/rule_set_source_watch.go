package rule

import (
	"context"
	"sync"

	"github.com/sagernet/fswatch"
	"github.com/sagernet/sing/common"
)

type sourceWatcherKey struct{}

// One watcher for a kernel's source rule files. Binary files still follow
// the existing low-memory policy; hot flags and node direct lists keep the
// same fswatch notifications and debounce, without a kevent thread per file.
func WithSourceRuleSetWatcher(ctx context.Context) context.Context {
	if !common.LowMemory {
		return ctx
	}
	return context.WithValue(ctx, sourceWatcherKey{}, &sourceRuleSetWatcher{sets: make(map[*LocalRuleSet]string)})
}

type sourceRuleSetWatcher struct {
	sync.Mutex
	sets    map[*LocalRuleSet]string
	watcher *fswatch.Watcher
	started bool
	err     error
}

func (w *sourceRuleSetWatcher) add(s *LocalRuleSet, path string) {
	w.Lock()
	defer w.Unlock()
	w.sets[s] = path
}

func (w *sourceRuleSetWatcher) start() error {
	w.Lock()
	defer w.Unlock()
	if w.started {
		return w.err
	}
	w.started = true
	seen := make(map[string]bool)
	var paths []string
	for _, path := range w.sets {
		if !seen[path] {
			paths = append(paths, path)
			seen[path] = true
		}
	}
	w.watcher, w.err = fswatch.NewWatcher(fswatch.Options{Path: paths, Callback: w.changed})
	if w.err == nil {
		w.err = w.watcher.Start()
	}
	if w.err != nil && w.watcher != nil {
		_ = w.watcher.Close()
	}
	return w.err
}

func (w *sourceRuleSetWatcher) changed(path string) {
	w.Lock()
	var sets []*LocalRuleSet
	for s, p := range w.sets {
		if p == path {
			sets = append(sets, s)
		}
	}
	w.Unlock()
	for _, s := range sets {
		if err := s.reloadFile(path); err != nil {
			s.logger.Error("reload rule-set ", s.tag, ": ", err)
		}
	}
}

func (w *sourceRuleSetWatcher) remove(s *LocalRuleSet) error {
	w.Lock()
	delete(w.sets, s)
	last := len(w.sets) == 0
	watcher := w.watcher
	w.Unlock()
	if last {
		return common.Close(common.PtrOrNil(watcher))
	}
	return nil
}
