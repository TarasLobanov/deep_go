package main

import (
	"reflect"
	"slices"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/assert"
)

type COWBuffer struct {
	data []byte
	refs *int32 // счетчик должен быть общим между всеми буферами, если они ссылаются на один и тот же массив байтов
}

func NewCOWBuffer(data []byte) COWBuffer {
	// Т.к. []byte это срез, то тут копирование по ссылке. Т.е. новый буфер будет ссылаться на тот же массив байтов, что и оригинальный
	// Т.о. пока в новом буфере не попытаются изменить значение, он будет ссылаться на оригинальный массив и экономить память
	refs := new(int32)
	*refs = 1
	return COWBuffer{
		data: data,
		refs: refs,
	}
}

func (b *COWBuffer) Clone() COWBuffer {
	// Массив байт в основе оригинального и нового буфера будет один и тот же. Т.е. это клонирование а не копирование
	// Счетчик увеличиваем, т.к. еще один буфер начинает ссылаться на общий массив байтов
	*b.refs++
	return COWBuffer{data: b.data, refs: b.refs}
}

func (b *COWBuffer) Close() {
	// Уменьшаем общий счетчик, чтобы другие буферы знали, что стал -1 буфер
	if b.refs != nil {
		*b.refs--
	}

	// Так GC удалит массив в основе буфера, если на него другие буферы не ссылаются
	b.refs = nil
	b.data = nil
}

func (b *COWBuffer) Update(index int, value byte) bool {
	if index < 0 || index >= len(b.data) {
		return false
	}

	// Если от буфера никто не клонировался и значит не ссылается на него, то прям в нем и меняем значение
	if *b.refs == 1 {
		b.data[index] = value
		return true
	}

	// А вот если кто-то уже клонировался и ссылается, то трогать массив нельзя. Надо сделать новый буфер,
	// сделав копию массива на который он ссылается и поменять значение уже в нем
	newBuffer := NewCOWBuffer(slices.Clone(b.data))
	newBuffer.data[index] = value

	// Уменьшаем общий счетчик, т.к. выше откопировались от него и он нам уже не нужен
	*b.refs--

	// И перенацеливаем текущий буфер на новый буфер.
	// А на старый массив байт будут ссылаться те буферы, которые до этого от него клонировались - для них ничего не изменится
	*b = newBuffer

	return true
}

func (b *COWBuffer) String() string {
	// Обходимся без создания нового массива байтов. Просто возвращаем указатель в виде строки на массив байтов, лежаший
	// в основе буфера
	return unsafe.String(unsafe.SliceData(b.data), len(b.data))
}

func TestCOWBuffer(t *testing.T) {
	data := []byte{'a', 'b', 'c', 'd'}
	buffer := NewCOWBuffer(data)
	defer buffer.Close()

	copy1 := buffer.Clone()
	copy2 := buffer.Clone()

	assert.Equal(t, unsafe.SliceData(data), unsafe.SliceData(buffer.data))
	assert.Equal(t, unsafe.SliceData(buffer.data), unsafe.SliceData(copy1.data))
	assert.Equal(t, unsafe.SliceData(copy1.data), unsafe.SliceData(copy2.data))

	assert.True(t, (*byte)(unsafe.SliceData(data)) == unsafe.StringData(buffer.String()))
	assert.True(t, (*byte)(unsafe.StringData(buffer.String())) == unsafe.StringData(copy1.String()))
	assert.True(t, (*byte)(unsafe.StringData(copy1.String())) == unsafe.StringData(copy2.String()))

	assert.True(t, buffer.Update(0, 'g'))
	assert.False(t, buffer.Update(-1, 'g'))
	assert.False(t, buffer.Update(4, 'g'))

	assert.True(t, reflect.DeepEqual([]byte{'g', 'b', 'c', 'd'}, buffer.data))
	assert.True(t, reflect.DeepEqual([]byte{'a', 'b', 'c', 'd'}, copy1.data))
	assert.True(t, reflect.DeepEqual([]byte{'a', 'b', 'c', 'd'}, copy2.data))

	assert.NotEqual(t, unsafe.SliceData(buffer.data), unsafe.SliceData(copy1.data))
	assert.Equal(t, unsafe.SliceData(copy1.data), unsafe.SliceData(copy2.data))

	copy1.Close()

	previous := copy2.data
	copy2.Update(0, 'f')
	current := copy2.data

	// 1 reference - don't need to copy buffer during update
	assert.Equal(t, unsafe.SliceData(previous), unsafe.SliceData(current))

	copy2.Close()
}

func TestCOWBuffer_CloneSharesRefs(t *testing.T) {
	original := NewCOWBuffer([]byte{'x', 'y', 'z'})
	defer original.Close()

	clone := original.Clone()
	defer clone.Close()

	clone.Update(0, 'w')

	assert.Equal(t, []byte{'w', 'y', 'z'}, clone.data)
	assert.Equal(t, []byte{'x', 'y', 'z'}, original.data)
}

func TestCOWBuffer_CloseDecrementsRefs(t *testing.T) {
	original := NewCOWBuffer([]byte{'a', 'b', 'c'})

	clone := original.Clone()
	clone.Close()

	previous := original.data
	original.Update(0, 'z')
	current := original.data

	assert.Equal(t, []byte{'z', 'b', 'c'}, original.data)
	assert.Equal(t, unsafe.SliceData(previous), unsafe.SliceData(current))

	original.Close()
}
