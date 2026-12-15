package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestArgs(t *testing.T) {
	t.Run("without quotes", func(t *testing.T) {
		assert.Equal(t, []string{"some", " ", "input"}, newArgs("some input").List())
	})

	t.Run("all input in quotes", func(t *testing.T) {
		assert.Equal(t, "some   input", newArgs("'some   input'").List()[0])
	})

	t.Run("parse several quoted strings", func(t *testing.T) {
		assert.Equal(t, []string{"first", "second", "the   third"}, newArgs("'first''second''the   third'").List())
	})

	t.Run("parse spaces", func(t *testing.T) {
		assert.Equal(t, []string{"first", " ", "second", " ", "third"}, newArgs("'first' second 'third'").List())
	})

	t.Run("unclosed quote", func(t *testing.T) {
		assert.Equal(t, []string{"some input"}, newArgs("'some input").List())
	})
}
