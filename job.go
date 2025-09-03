package main

import "time"

type Job struct {
	ID       string
	FileName string
	Created  time.Time
	Updated  time.Time
	Success  bool
}