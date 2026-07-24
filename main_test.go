package main

// Пишите тесты в этом файле
import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerateRandomElements(t *testing.T) {

	require.Equal(t, []int{}, generateRandomElements(0))
	require.Equal(t, []int{}, generateRandomElements(-1))
	require.Equal(t, 1, len(generateRandomElements(1)))
	require.Equal(t, 5, len(generateRandomElements(5)))
}
func TestMaximum(t *testing.T) {

	assert.Equal(t, 0, maximum([]int{}))
	assert.Equal(t, 1, maximum([]int{1}))
	assert.Equal(t, 7, maximum([]int{7, 7, 7, 7}))
	assert.Equal(t, 99, maximum([]int{0, 1, 6, 99, 10}))

}
