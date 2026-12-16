package genrouter

import (
	"hotgo/addons/webSearch/controller/admin/job"
	"hotgo/addons/webSearch/controller/admin/quality"
	"hotgo/addons/webSearch/controller/admin/site"
)

func init() {
	LoginRequiredRouter = append(LoginRequiredRouter, site.Site, job.Job, quality.Quality)
}
