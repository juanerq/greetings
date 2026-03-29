package greetings

import (
	"errors"
	"fmt"
	"math/rand"
	"strings"
)

var msgFormats = []string{
	"¡Hola, %v! ¡Bienvenido!",
	"¿Que tal, %v? ¡Bienvenido!",
	"Holi, %v ¡Bienvenido!",
}

func Hello(name string) (string, error) {
	name = strings.TrimSpace(name)

	if name == "" {
		return "", errors.New("Nombre vacío")
	}

	format := randomFormat()

	message := fmt.Sprintf(format, name)

	return message, nil
}

func Hellos(names []string) (map[string]string, error) {
	greetings := make(map[string]string)

	for _, name := range names {
		greeting, error := Hello(name)
		if error != nil {
			return greetings, error
		}

		greetings[name] = greeting
	}

	return greetings, nil
}

func randomFormat() string {
	num := rand.Intn(len(msgFormats))
	return msgFormats[num]
}
