package main

import (
	"errors"
	"fmt"
	"log"
	"sync"
	"time"
)

var (
	ErrNotImplemented = errors.New("not implemented")
	ErrTruckNotFound  = errors.New("truck not found")
)

type Truck interface {
	LoadCargo() error
	UnloadCargo() error
}

type NormalTruck struct {
	id    string
	cargo int
}

type ElectricTruck struct {
	id    string
	cargo int
}

func (t *NormalTruck) LoadCargo() error {
	return nil
}

func (t *NormalTruck) UnloadCargo() error {
	return nil
}
func (t *ElectricTruck) LoadCargo() error {
	return nil
}

func (t *ElectricTruck) UnloadCargo() error {
	return nil
}

func processTruck(truck Truck) error {
	fmt.Printf("Processing truck: %+v\n", truck)

	time.Sleep(time.Second * 1)

	err := truck.LoadCargo()
	if err != nil {
		return fmt.Errorf("error loading cargo: %w", err)
	}

	err = truck.UnloadCargo()
	if err != nil {
		return fmt.Errorf("error unloading cargo: %w", err)
	}

	return nil
}

func processFleet(trucks []Truck) error {
	var wg sync.WaitGroup
	for _, t := range trucks {
		wg.Add(1)
		go func(t Truck) {
			processTruck(t)
			wg.Done()
		}(t)
	}
	wg.Wait()
	return nil
}

func main() {
	fleet := []Truck{
		&NormalTruck{
			id:    "truck-1",
			cargo: 10,
		},
		&NormalTruck{
			id:    "truck-2",
			cargo: 20,
		},
		&ElectricTruck{
			id:    "truck-3",
			cargo: 30,
		},
		&ElectricTruck{
			id:    "truck-4",
			cargo: 40,
		},
	}

	err := processFleet(fleet)
	if err != nil {
		log.Fatal(err)
	}

}
