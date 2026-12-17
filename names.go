package main

import "math/rand"

var brainAdj = []string{
	"brave", "quiet", "swift", "clever", "calm", "eager", "gentle", "lucky",
	"merry", "noble", "proud", "rapid", "shrewd", "silly", "sneaky", "steady",
	"vivid", "witty", "zany", "keen",
}

var brainAnimal = []string{
	"otter", "falcon", "lynx", "heron", "martin", "puffin", "quail", "stork",
	"badger", "civet", "dingo", "ermine", "fox", "gecko", "hare", "ibex",
	"jackal", "koala", "lemur", "mink",
}

// brainName returns a random adjective-animal pair that no running brain has
// taken, so nicknames stay unique and readable.
func brainName(taken map[string]bool) string {
	for i := 0; i < 200; i++ {
		n := brainAdj[rand.Intn(len(brainAdj))] + "-" + brainAnimal[rand.Intn(len(brainAnimal))]
		if !taken[n] {
			return n
		}
	}
	return brainAdj[rand.Intn(len(brainAdj))] + "-" + brainAnimal[rand.Intn(len(brainAnimal))] + "-" + itoa(rand.Intn(1000))
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	return string(b)
}