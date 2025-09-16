package main

import (
	"errors"
	"fmt"
	"log"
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

func processTruck(truck Truck) error {
	fmt.Printf("Processing truck: %+v\n", truck)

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

func main() {
	trucks := []*NormalTruck{
		{id: "truck-1"},
		{id: "truck-2"},
		{id: "truck-3"},
	}

	// etrucks := []ElectricTruck{
	// 	{id: "etruck-1"},
	// 	{id: "etruck-2"},
	// 	{id: "etruck-3"},
	// }

	for _, truck := range trucks {
		fmt.Printf("Truck %s has arrived. \n", truck.id)

		err := processTruck(truck)
		if err != nil {
			log.Fatalf("Error processing truck: %s", err)
		}

		fmt.Printf("Truck %s departed. \n", truck.id)
	}

	// // interface{} -> any

	// person := make(map[string]interface{})
	// person["name"] = "jonathan"
	// person["age"] = 38

	// name, exists := person["name"].(string)
	// if !exists {
	// 	log.Fatal("name does not exist")
	// }
	// age, exists := person["name"].(int)
	// if !exists {
	// 	log.Fatal("age does not exist")
	// }

}
