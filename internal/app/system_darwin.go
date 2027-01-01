package app

// dataHome is where programs keep their data, in the home folder.
const dataHome = "Library/Application Support"

// devices lists the microphones and speakers. MyGo knows only the system's choice of them, and this app has no list for them yet.
func devices() (Devices, error) { return Devices{Microphones: []Device{}, Speakers: []Device{}}, nil }

// pick says which device MyGo's audio gets when it asks for the system's choice. Here it is always that.
func pick(string, string) {}
