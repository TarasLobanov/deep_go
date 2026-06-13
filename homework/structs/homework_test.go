package main

import (
	"math"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/assert"
)

type Option func(*GamePerson)

func WithName(name string) func(*GamePerson) {
	return func(person *GamePerson) {
		copy(person.name[:], name)
	}
}

func WithCoordinates(x, y, z int) func(*GamePerson) {
	return func(person *GamePerson) {
		person.x = int32(x)
		person.y = int32(y)
		person.z = int32(z)
	}
}

func WithGold(gold int) func(*GamePerson) {
	return func(person *GamePerson) {
		person.gold = int32(gold)
	}
}

func WithMana(mana int) func(*GamePerson) {
	return func(person *GamePerson) {
		person.packed = person.packed&^uint32(0x3FF) | uint32(mana)&0x3FF
	}
}

func WithHealth(health int) func(*GamePerson) {
	return func(person *GamePerson) {
		person.packed = person.packed&^(uint32(0x3FF)<<10) | (uint32(health)&0x3FF)<<10
	}
}

func WithRespect(respect int) func(*GamePerson) {
	return func(person *GamePerson) {
		person.packed = person.packed&^(uint32(0xF)<<20) | (uint32(respect)&0xF)<<20
	}
}

func WithStrength(strength int) func(*GamePerson) {
	return func(person *GamePerson) {
		person.packed = person.packed&^(uint32(0xF)<<24) | (uint32(strength)&0xF)<<24
	}
}

func WithExperience(experience int) func(*GamePerson) {
	return func(person *GamePerson) {
		person.expLvl = person.expLvl&0x0F | (uint8(experience)&0xF)<<4
	}
}

func WithLevel(level int) func(*GamePerson) {
	return func(person *GamePerson) {
		person.expLvl = person.expLvl&0xF0 | uint8(level)&0xF
	}
}

func WithHouse() func(*GamePerson) {
	return func(person *GamePerson) {
		person.flags |= 1
	}
}

func WithGun() func(*GamePerson) {
	return func(person *GamePerson) {
		person.flags |= 2
	}
}

func WithFamily() func(*GamePerson) {
	return func(person *GamePerson) {
		person.flags |= 4
	}
}

func WithType(personType int) func(*GamePerson) {
	return func(person *GamePerson) {
		person.flags = person.flags&^uint8(0x18) | (uint8(personType)&0x3)<<3
	}
}

const (
	BuilderGamePersonType = iota
	BlacksmithGamePersonType
	WarriorGamePersonType
)

type GamePerson struct {
	name   [42]byte // 42 байт
	expLvl uint8    // 1 байт - experience(4 бит) + level(4 бит)
	flags  uint8    // 1 байт - hasHouse + hasGun + hasFamily + type
	x      int32    // 4 байт
	y      int32    // 4 байт
	z      int32    // 4 байт
	gold   int32    // 4 байт
	packed uint32   // 4 байт - mana(10) + health(10) + respect(4) + strength(4)
}

func NewGamePerson(options ...Option) GamePerson {
	p := GamePerson{}
	for _, o := range options {
		o(&p)
	}
	return p
}

func (p *GamePerson) Name() string {
	n := len(p.name)
	for i, b := range p.name {
		if b == 0 {
			n = i
			break
		}
	}
	return string(p.name[:n])
}

func (p *GamePerson) X() int    { return int(p.x) }
func (p *GamePerson) Y() int    { return int(p.y) }
func (p *GamePerson) Z() int    { return int(p.z) }
func (p *GamePerson) Gold() int { return int(p.gold) }

func (p *GamePerson) Mana() int       { return int(p.packed & 0x3FF) }
func (p *GamePerson) Health() int     { return int((p.packed >> 10) & 0x3FF) }
func (p *GamePerson) Respect() int    { return int((p.packed >> 20) & 0xF) }
func (p *GamePerson) Strength() int   { return int((p.packed >> 24) & 0xF) }
func (p *GamePerson) Experience() int { return int((p.expLvl >> 4) & 0xF) }
func (p *GamePerson) Level() int      { return int(p.expLvl & 0xF) }

func (p *GamePerson) HasHouse() bool   { return p.flags&1 != 0 }
func (p *GamePerson) HasGun() bool     { return p.flags&2 != 0 }
func (p *GamePerson) HasFamilty() bool { return p.flags&4 != 0 }
func (p *GamePerson) Type() int        { return int((p.flags >> 3) & 0x3) }

func TestGamePerson(t *testing.T) {
	assert.LessOrEqual(t, unsafe.Sizeof(GamePerson{}), uintptr(64))

	const x, y, z = math.MinInt32, math.MaxInt32, 0
	const name = "aaaaaaaaaaaaa_bbbbbbbbbbbbb_cccccccccccccc"
	const personType = BuilderGamePersonType
	const gold = math.MaxInt32
	const mana = 1000
	const health = 1000
	const respect = 10
	const strength = 10
	const experience = 10
	const level = 10

	options := []Option{
		WithName(name),
		WithCoordinates(x, y, z),
		WithGold(gold),
		WithMana(mana),
		WithHealth(health),
		WithRespect(respect),
		WithStrength(strength),
		WithExperience(experience),
		WithLevel(level),
		WithHouse(),
		WithFamily(),
		WithType(personType),
	}

	person := NewGamePerson(options...)
	assert.Equal(t, name, person.Name())
	assert.Equal(t, x, person.X())
	assert.Equal(t, y, person.Y())
	assert.Equal(t, z, person.Z())
	assert.Equal(t, gold, person.Gold())
	assert.Equal(t, mana, person.Mana())
	assert.Equal(t, health, person.Health())
	assert.Equal(t, respect, person.Respect())
	assert.Equal(t, strength, person.Strength())
	assert.Equal(t, experience, person.Experience())
	assert.Equal(t, level, person.Level())
	assert.True(t, person.HasHouse())
	assert.True(t, person.HasFamilty())
	assert.False(t, person.HasGun())
	assert.Equal(t, personType, person.Type())
}
