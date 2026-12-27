// Your company in Delivery. The game runs this program, and every push to the main branch starts the new version of it.
package main

import delivery "github.com/oduvan/simgit-delivery-go"

func main() {
	delivery.On.Idle(carIsFree)
	delivery.Run()
}

// carIsFree is called by the game each time when one of your cars has nothing to do.
func carIsFree(event delivery.IdleEvent) {
	car, _ := delivery.Me.Car(event.Car)
	storage := delivery.City.Nearest(car.Place, "storage")
	if car.Place == storage.Place {
		delivery.Log("Car", car.ID, "stands at", storage.Name, "and could load the goods of an order.")
		return
	}
	delivery.Log("Car", car.ID, "is free, and drives to", storage.Name)
	car.GoTo(storage.Place, delivery.Reason("the nearest storage"))
}

// Where to go from here:
//
//   - delivery.City.Orders() gives every open order: what it needs, which shop waits for it, what it pays and until when.
//   - car.Load(order.ID) takes an order at a storage that has its goods. car.Deliver(order.ID) at the shop brings you the money.
//   - A car burns fuel and wears out. Stations help: car.Refuel() and car.Service().
//
// "First steps" shows a whole program that earns money: https://delivery.simgit.io/docs/first-steps#_5-make-the-car-deliver
