// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package browser

import "time"

func init() {
	plainHTTPOK = true // the fixtures are plain-http httptest servers
	quietPeriod = 100 * time.Millisecond
}
