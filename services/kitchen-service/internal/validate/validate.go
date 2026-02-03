package validate

import (
	"database/sql"
	"fmt"
	"strings"
)

type Validate struct {
	DB *sql.DB
}

func New(db *sql.DB) *Validate {
	return &Validate{DB: db}
}

var validOrderTypes = map[string]bool{
	"dine_in":  true,
	"takeout":  true,
	"delivery": true,
	"allTypes": true,
}

func (v *Validate) ValidateFlags(mode string, workerName string, orderTypes string, heartBeat int, prefetch int) (bool, error) {
	if mode == "" {
		return false, fmt.Errorf("required. mode must be set to kitchen-worker: %s", mode)
	}

	if mode != "kitchen-worker" {
		return false, fmt.Errorf("required. mode must be set to kitchen-worker: %s", mode)
	}

	ok, err := v.CheckWorkerName(workerName)
	if !ok || err != nil {
		return false, err
	}

	ok, err = v.CheckOrderTypes(orderTypes)
	if !ok || err != nil {
		return false, err
	}

	if heartBeat < 1 {
		return false, fmt.Errorf("invalid heartbeat: %d", heartBeat)
	}

	if prefetch < 1 {
		return false, fmt.Errorf("invalid prefetch: %d", prefetch)
	}

	return true, nil
}

func (v *Validate) CheckWorkerName(workerName string) (bool, error) {
	if workerName == "" {
		return false, fmt.Errorf("required. unique name for the worker (e.g., chef_mario): %s", workerName)
	}

	// TODO: check workerName in Db

	return true, nil
}

func (c *Validate) CheckOrderTypes(orderTypes string) (bool, error) {
	if orderTypes == "" {
		orderTypes = "allTypes"
	}

	types := strings.Split(orderTypes, ", ")

	for _, t := range types {
		if !validOrderTypes[t] {
			return false, fmt.Errorf("invalid order types: %s", t)
		}
	}

	return true, nil
}
