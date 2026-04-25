package main

import (
	_ "github.com/mattn/go-sqlite3"
)

type Temple struct {
	Name      string
	GitHubUrl string
}

func InitTemple() []*Temple {
	templeList := []*Temple{
		&Temple{
			Name:      "Fiber",
			GitHubUrl: "https://github.com/janghanul090801/go-backend-clean-architecture-fiber",
		},
		&Temple{
			Name:      "Spine",
			GitHubUrl: "https://github.com/janghanul090801/spine-clean-architecture",
		},
	}

	return templeList
}
