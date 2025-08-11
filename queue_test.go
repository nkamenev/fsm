package fsm

import (
	"testing"

	assertion "github.com/stretchr/testify/assert"
)

func TestMultiQueue(t *testing.T) {
	mq := newMultiQueue[string, string](2)
	assert := assertion.New(t)

	testsPush := []struct {
		event string
		from  []string
		exp   map[string][]string
	}{
		{
			"ab", []string{"a"},
			map[string][]string{
				"a": {"ab"},
			},
		},
		{
			"bb", []string{"b"},
			map[string][]string{
				"a": {"ab"},
				"b": {"bb"},
			},
		},
		{
			"aa", []string{"a"},
			map[string][]string{
				"a": {"ab", "aa"},
				"b": {"bb"},
			},
		},
		{
			"abab", []string{"a", "b"},
			map[string][]string{
				"a": {"ab", "aa", "abab"},
				"b": {"bb", "abab"},
			},
		},
		{
			"abcabc", []string{"a", "b", "c"},
			map[string][]string{
				"a": {"ab", "aa", "abab", "abcabc"},
				"b": {"bb", "abab", "abcabc"},
				"c": {"abcabc"},
			},
		},
	}

	for _, tc := range testsPush {
		t.Run(tc.event, func(t *testing.T) {
			mq.push(tc.from, tc.event)
			assert.Equal(len(tc.exp), len(mq.queues))
			for state, events := range tc.exp {
				q, ok := mq.queues[state]
				assert.True(ok)
				node := q.head
				for _, event := range events {
					assert.Equal(event, node.event)
					node = node.next
				}
			}
		})
	}

	testsPop := []struct {
		state, expEvent string
		expQueues       map[string][]string
		ok              bool
	}{
		{
			"a", "ab",
			map[string][]string{
				"a": {"aa", "abab", "abcabc"},
				"b": {"bb", "abab", "abcabc"},
				"c": {"abcabc"},
			}, true,
		},
		{
			"invalid", "",
			map[string][]string{
				"a": {"aa", "abab", "abcabc"},
				"b": {"bb", "abab", "abcabc"},
				"c": {"abcabc"},
			}, false,
		},
		{
			"c", "abcabc",
			map[string][]string{
				"a": {"aa", "abab"},
				"b": {"bb", "abab"},
				"c": {},
			}, true,
		},
		{
			"b", "bb",
			map[string][]string{
				"a": {"aa", "abab"},
				"b": {"abab"},
				"c": {},
			}, true,
		},
		{
			"a", "aa",
			map[string][]string{
				"a": {"abab"},
				"b": {"abab"},
				"c": {},
			}, true,
		},
		{
			"a", "abab",
			map[string][]string{"a": {}, "b": {}, "c": {}},
			true,
		},
	}

	for _, tc := range testsPop {
		t.Run(tc.state, func(t *testing.T) {
			_event, ok := mq.pop(tc.state)
			assert.Equal(tc.ok, ok)
			assert.Equal(tc.expEvent, _event)
			assert.Equal(len(tc.expQueues), len(mq.queues))
			for state, events := range tc.expQueues {
				q, ok := mq.queues[state]
				assert.True(ok)
				node := q.head
				for _, event := range events {
					assert.Equal(event, node.event)
					node = node.next
				}
			}
		})
	}
}

func BenchmarkMultiQueuePushSingleState(b *testing.B) {
	mq := newMultiQueue[string, string](1)
	event := "ab"
	states := []string{"a"}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		mq.push(states, event)
		popAll(mq, states)
	}
}

func BenchmarkMultiQueuePushMultipleStates(b *testing.B) {
	mq := newMultiQueue[string, string](3)
	event := "ab"
	states := []string{"a", "b", "c"}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		mq.push(states, event)
		popAll(mq, states)
	}
}

func BenchmarkMultiQueuePushPopCombined(b *testing.B) {
	mq := newMultiQueue[string, string](2)
	event := "ab"
	states := []string{"a", "b"}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		mq.push(states, event)
		popAll(mq, states)
	}
}

func popAll[E comparable, S comparable](mq *multiQueue[E, S], states []S) {
	for _, s := range states {
		mq.pop(s)
	}
}
