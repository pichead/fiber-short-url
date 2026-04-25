package generate

import (
	"math/rand"
)

type Generator interface {
	GenerateRandomString(length int) string
	GenerateRandomStringOfNumbers(length int) string
}

type generator struct {
	charset    string
	numCharset string
}

func NewGenerator() Generator {
	return &generator{
		charset:    "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789",
		numCharset: "0123456789",
	}
}

func (g *generator) GenerateRandomString(length int) string {
	result := make([]byte, length)

	for i := range result {
		result[i] = g.charset[rand.Intn(len(g.charset))]
	}

	return string(result)

}

func (g *generator) GenerateRandomStringOfNumbers(length int) string {
	result := make([]byte, length)

	for i := range result {
		result[i] = g.numCharset[rand.Intn(len(g.numCharset))]
	}

	return string(result)

}
