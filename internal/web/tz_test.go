// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import "time"

// pages show local time; snapshots and assertions are written in UTC
func init() { time.Local = time.UTC }
