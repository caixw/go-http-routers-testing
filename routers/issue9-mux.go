// SPDX-FileCopyrightText: 2017-2026 caixw
//
// SPDX-License-Identifier: MIT

package routers

import (
	"net/http"

	"github.com/issue9/mux/v9/examples/std"

	"github.com/caixw/go-http-routers-testing/apis"
)

func init() {
	routers = append(routers, &Router{
		ID:   "issue9-mux-v9",
		Name: "issue9-mux/v9",
		URL:  "https://github.com/issue9/mux",
		Load: issue9MuxLoad,
	})
}

func issue9MuxLoad(c *apis.Collection) ServeFunc {
	router := std.NewRouter("mux")
	for _, api := range c.APIS {
		router.Handle(api.Brace, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_ = std.GetParams(r)
			w.Write([]byte(r.URL.Path))
		}), nil, api.Method)
	}
	return stdServeFunc(router)
}
