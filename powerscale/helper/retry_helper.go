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
	"strings"
	"time"
)

// retryPause is the pause between two attempts of retryWhile.
var retryPause = 2 * time.Second

// retryWhile calls call until it succeeds, fails with an error that retryable rejects, or wait has passed; it then
// returns the last error. It is meant for OneFS refusals that only last a moment, such as a busy configuration.
func retryWhile(ctx context.Context, wait time.Duration, retryable func(error) bool, call func() error) error {
	deadline := time.Now().Add(wait)
	for {
		err := call()
		if err == nil || !retryable(err) || time.Now().Add(retryPause).After(deadline) {
			return err
		}
		select {
		case <-ctx.Done():
			return err
		case <-time.After(retryPause):
		}
	}
}

// errorSays tells whether the OneFS error message of err contains text.
func errorSays(err error, text string) bool {
	return strings.Contains(GetErrorString(err, ""), text)
}
