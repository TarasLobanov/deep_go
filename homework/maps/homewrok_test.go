package main

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
)

// go test -v homework_test.go
type OrderedMap struct {
	root *Node
	size int
}

type Node struct {
	key       int
	value     int
	leftNode  *Node
	rightNode *Node
}

func NewOrderedMap() OrderedMap {
	return OrderedMap{}
}

func (m *OrderedMap) Insert(key, value int) {
	if m.root == nil {
		m.root = &Node{key: key, value: value}
		m.size = 1
		return
	}
	if m.root.insert(key, value) {
		m.size++
	}
}

func (n *Node) insert(key, value int) bool {
	if key == n.key {
		n.value = value
		return false
	}
	if key < n.key {
		if n.leftNode == nil {
			n.leftNode = &Node{key: key, value: value}
			return true
		}
		return n.leftNode.insert(key, value)
	}
	if n.rightNode == nil {
		n.rightNode = &Node{key: key, value: value}
		return true
	}
	return n.rightNode.insert(key, value)
}

func (m *OrderedMap) Erase(key int) {
	if m.size == 0 {
		return
	}
	newRoot, erased := m.root.eraseNode(key)
	m.root = newRoot
	if erased {
		m.size--
	}
}

func (n *Node) eraseNode(key int) (*Node, bool) {
	if key < n.key {
		if n.leftNode != nil {
			newLeft, erased := n.leftNode.eraseNode(key)
			n.leftNode = newLeft
			return n, erased
		}
		return n, false
	}
	if key > n.key {
		if n.rightNode != nil {
			newRight, erased := n.rightNode.eraseNode(key)
			n.rightNode = newRight
			return n, erased
		}
		return n, false
	}
	if n.leftNode == nil {
		return n.rightNode, true
	}
	if n.rightNode == nil {
		return n.leftNode, true
	}
	successor := n.rightNode.min()
	n.key = successor.key
	n.value = successor.value
	newRight, _ := n.rightNode.eraseNode(successor.key)
	n.rightNode = newRight
	return n, true
}

func (n *Node) min() *Node {
	if n.leftNode == nil {
		return n
	}
	return n.leftNode.min()
}

func (m *OrderedMap) Contains(key int) bool {
	if m.size == 0 {
		return false
	}
	return m.root.contains(key)
}

func (n *Node) contains(key int) bool {
	if key == n.key {
		return true
	}
	if key < n.key {
		if n.leftNode == nil {
			return false
		}
		return n.leftNode.contains(key)
	}
	if n.rightNode == nil {
		return false
	}
	return n.rightNode.contains(key)
}

func (m *OrderedMap) Size() int {
	return m.size
}

func (m *OrderedMap) ForEach(action func(int, int)) {
	if m.size == 0 {
		return
	}
	m.root.forEach(action)
}

func (n *Node) forEach(action func(int, int)) {
	if n.leftNode != nil {
		n.leftNode.forEach(action)
	}
	action(n.key, n.value)
	if n.rightNode != nil {
		n.rightNode.forEach(action)
	}
}

func TestCircularQueue(t *testing.T) {
	data := NewOrderedMap()
	assert.Zero(t, data.Size())

	data.Insert(10, 10)
	data.Insert(5, 5)
	data.Insert(15, 15)
	data.Insert(2, 2)
	data.Insert(4, 4)
	data.Insert(12, 12)
	data.Insert(14, 14)

	assert.Equal(t, 7, data.Size())
	assert.True(t, data.Contains(4))
	assert.True(t, data.Contains(12))
	assert.False(t, data.Contains(3))
	assert.False(t, data.Contains(13))

	var keys []int
	expectedKeys := []int{2, 4, 5, 10, 12, 14, 15}
	data.ForEach(func(key, _ int) {
		keys = append(keys, key)
	})

	assert.True(t, reflect.DeepEqual(expectedKeys, keys))

	data.Erase(15)
	data.Erase(14)
	data.Erase(2)

	assert.Equal(t, 4, data.Size())
	assert.True(t, data.Contains(4))
	assert.True(t, data.Contains(12))
	assert.False(t, data.Contains(2))
	assert.False(t, data.Contains(14))

	keys = nil
	expectedKeys = []int{4, 5, 10, 12}
	data.ForEach(func(key, _ int) {
		keys = append(keys, key)
	})

	assert.True(t, reflect.DeepEqual(expectedKeys, keys))
}
