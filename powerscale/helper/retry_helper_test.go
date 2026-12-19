/*
Copyright (c) 2026 Dell Inc. or its subsidiaries. All Rights Reserved.

Licensed under the Mozilla Public License Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://mozilla.org/MPL/2.0/


Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package helper

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestRetryWhile(t *testing.T) {
	defer func(p time.Duration) { retryPause = p }(retryPause)
	retryPause = time.Millisecond
	busy := errors.New("busy")
	other := errors.New("other")
	isBusy := func(err error) bool { return errors.Is(err, busy) }

	calls := 0
	err := retryWhile(context.Background(), time.Second, isBusy, func() error {
		calls++
		if calls < 3 {
			return busy
		}
		return nil
	})
	if err != nil || calls != 3 {
		t.Fatalf("retryable error then success: err %v, calls %d", err, calls)
	}

	calls = 0
	err = retryWhile(context.Background(), time.Second, isBusy, func() error { calls++; return other })
	if !errors.Is(err, other) || calls != 1 {
		t.Fatalf("other error: err %v, calls %d", err, calls)
	}

	calls = 0
	err = retryWhile(context.Background(), 20*time.Millisecond, isBusy, func() error { calls++; return busy })
	if !errors.Is(err, busy) || calls < 2 {
		t.Fatalf("deadline: err %v, calls %d", err, calls)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	calls = 0
	err = retryWhile(ctx, time.Minute, isBusy, func() error { calls++; return busy })
	if !errors.Is(err, busy) || calls != 1 {
		t.Fatalf("cancelled: err %v, calls %d", err, calls)
	}
}
