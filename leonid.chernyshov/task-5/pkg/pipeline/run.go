package pipeline

import (
	"context"
	"sync"
)

func (p *Pipeline) Run(ctx context.Context) error {
	p.mu.Lock()

	if p.running {
		p.mu.Unlock()

		return errAlreadyRunning
	}

	p.running = true
	p.mu.Unlock()

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	failures := make(chan error, 1)

	var group sync.WaitGroup

	for _, worker := range p.workers {
		group.Add(1)

		go func(fn func(context.Context) error) {
			defer group.Done()

			if err := fn(runCtx); err != nil {
				select {
				case failures <- err:
					cancel()
				default:
				}
			}
		}(worker)
	}

	<-runCtx.Done()

	close(p.stopCh)

	group.Wait()

	p.sendMu.Lock()
	for _, ch := range p.channels {
		close(ch)
	}
	p.sendMu.Unlock()

	select {
	case err := <-failures:
		return err
	default:
		return nil
	}
}
