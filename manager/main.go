package main

import (
	"errors"
)

var ErrTruckNotFound = errors.New("truck not found")

type FleetManager interface {
	AddTruck(id string, cargo int) error
	GetTruck(id string) (*Truck, error)
	RemoveTruck(id string) error
	UpdateTruckCargo(id string, cargo int) error
}

type Truck struct {
	ID    string
	Cargo int
}

type truckManager struct {
	trucks map[string]*Truck
}

func (tm *truckManager) AddTruck(id string, cargo int) error {
	t := Truck{ID: id, Cargo: cargo}
	tm.trucks[id] = &t
	return nil
}

func (tm *truckManager) GetTruck(id string) (*Truck, error) {
	truck, ok := tm.trucks[id]
	if !ok {
		return nil, ErrTruckNotFound
	}
	return truck, nil
}

func (tm *truckManager) RemoveTruck(id string) error {
	_, ok := tm.trucks[id]
	if !ok {
		return ErrTruckNotFound
	}
	delete(tm.trucks, id)
	return nil
}

func NewTruckManager() truckManager {
	return truckManager{
		trucks: make(map[string]*Truck),
	}
}

func (tm *truckManager) UpdateTruckCargo(id string, cargo int) error {
	truck, ok := tm.trucks[id]
	if !ok {
		return ErrTruckNotFound
	}
	truck.Cargo = cargo
	return nil
}
