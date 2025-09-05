package clid

import (
	"github.com/stretchr/testify/assert"
	"sync"
	"testing"
)

func Test_CLIDGenerate1000IDs(t *testing.T) {
	var wg sync.WaitGroup
	var mu sync.Mutex
	assert := assert.New(t)
	mapTimeID := make(map[int64][]CLID)
	generatedIDs := make([]CLID, 0)

	Configure("B", ModeReadable)

	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			id := New()

			mu.Lock()
			generatedIDs = append(generatedIDs, id)

			mu.Unlock()
		}()
	}

	wg.Wait()

	for _, id := range generatedIDs {
		mapTimeID[id.timeUnix] = append(mapTimeID[id.timeUnix], id)
	}

	for _, ids := range mapTimeID {
		idExists := make(map[uint16]bool)
		for _, id := range ids {
			if idExists[id.Code] {
				assert.Failf("Duplicate code found", "Code %s was generated more than once", id.String())
			} else {
				idExists[id.Code] = true
			}
		}
	}

	idStringExists := make(map[string]bool)
	for _, id := range generatedIDs {
		if idStringExists[id.String()] {
			assert.Failf("Duplicate code found", "Code %s was generated more than once", id.String())
		} else {
			idStringExists[id.String()] = true
		}
	}

	idLongExists := make(map[uint64]bool)
	for _, id := range generatedIDs {
		if idLongExists[id.Long()] {
			assert.Failf("Duplicate code found", "Code %d was generated more than once", id.Long())
		} else {
			idLongExists[id.Long()] = true
		}
	}

	assert.Equal(1000, len(generatedIDs))
}
