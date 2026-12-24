package main

import "image/color"

// col is a colour of the props and of the icons, an index into inks: both
// use the one table, so a picture on a book, on the shelf it belongs to and
// in the objective line is the same picture in the same colours.
type col uint8

const (
	none col = iota
	ink
	cream
	paper
	paperDk
	white
	gold
	goldDk
	goldLt
	glow
	glowWarm
	glowSky
	steel
	steelDk
	steelLt
	iron
	ironDk
	wood
	woodDk
	woodLt
	straw
	strawDk
	red
	redDk
	redLt
	pink
	blue
	blueDk
	blueLt
	teal
	tealLt
	green
	greenDk
	greenLt
	leaf // a green that moves in the wind
	violet
	violetLt
	stone
	stoneDk
	stoneLt
	carrot
	carrotLt
	onion
	onionLt
	fur
	furLt
	crust
	crustDk
	water
	waterLt
	burnt
	giant
	giantDk
	mud
	brick
	brickDk
	night
	lastCol
)

// inkDef is one colour: glowing by itself, or moving in the wind.
type inkDef struct {
	rgb  uint32
	glow bool
	sway bool
}

// inks are the colours. Fire and light are gold: orange and red light is
// danger (docs/ui.md), and nothing here is dangerous.
var inks = [lastCol]inkDef{
	ink:      {rgb: 0x2A2230},
	cream:    {rgb: 0xFFF4DC},
	paper:    {rgb: 0xEFE0BC},
	paperDk:  {rgb: 0xCBB488},
	white:    {rgb: 0xFFFDF5},
	gold:     {rgb: 0xD9A441},
	goldDk:   {rgb: 0xA8782A},
	goldLt:   {rgb: 0xF6D98A},
	glow:     {rgb: 0xFFF2C0, glow: true},
	glowWarm: {rgb: 0xFFD070, glow: true},
	glowSky:  {rgb: 0x7CC4F2, glow: true},
	steel:    {rgb: 0xA9B0BA},
	steelDk:  {rgb: 0x7C848F},
	steelLt:  {rgb: 0xDDE2E8},
	iron:     {rgb: 0x555C68},
	ironDk:   {rgb: 0x383D47},
	wood:     {rgb: 0x80542E},
	woodDk:   {rgb: 0x5C381F},
	woodLt:   {rgb: 0xA8764A},
	straw:    {rgb: 0xDDBB62},
	strawDk:  {rgb: 0xB48F3E},
	red:      {rgb: 0xB5382F},
	redDk:    {rgb: 0x862823},
	redLt:    {rgb: 0xD8675A},
	pink:     {rgb: 0xE9A6A0},
	blue:     {rgb: 0x3E66A0},
	blueDk:   {rgb: 0x2B4672},
	blueLt:   {rgb: 0x79A5D6},
	teal:     {rgb: 0x2E7870},
	tealLt:   {rgb: 0x5FB3A6},
	green:    {rgb: 0x5E9440},
	greenDk:  {rgb: 0x3C6E33},
	greenLt:  {rgb: 0x9CCB62},
	leaf:     {rgb: 0x5E9440, sway: true},
	violet:   {rgb: 0x6A4C86},
	violetLt: {rgb: 0x9F88C0},
	stone:    {rgb: 0x9C9992},
	stoneDk:  {rgb: 0x6C6C72},
	stoneLt:  {rgb: 0xBDB9AE},
	carrot:   {rgb: 0xDE8A3A},
	carrotLt: {rgb: 0xEBAC62},
	onion:    {rgb: 0xC79A56},
	onionLt:  {rgb: 0xE8CB90},
	fur:      {rgb: 0x7B5236},
	furLt:    {rgb: 0xCBA57E},
	crust:    {rgb: 0xC48A4A},
	crustDk:  {rgb: 0x8F5E2E},
	water:    {rgb: 0x4F9CC0},
	waterLt:  {rgb: 0xA6DCEA},
	burnt:    {rgb: 0x33261E},
	giant:    {rgb: 0xF6D27A},
	giantDk:  {rgb: 0xC79238},
	mud:      {rgb: 0x6E5138},
	brick:    {rgb: 0xB99A78},
	brickDk:  {rgb: 0x93775A},
	night:    {rgb: 0x232B4A},
}

func (c col) rgba() color.NRGBA {
	if c == none {
		return color.NRGBA{}
	}
	v := inks[c].rgb
	return color.NRGBA{uint8(v >> 16), uint8(v >> 8), uint8(v), 255}
}

// letters are the colours the little pictures of pictures.go are drawn in.
var letters = map[byte]col{
	'k': ink, 'w': cream, 'W': white, 'y': gold, 'Y': goldLt, 'D': goldDk, 'G': glow, 'A': glowWarm,
	'b': blue, 'B': blueLt, 'r': red, 'R': redLt, 'p': pink, 'g': green, 'l': greenLt, 'd': greenDk,
	'n': wood, 'N': woodDk, 'm': woodLt, 's': steel, 'S': steelLt, 'i': iron, 'o': crust, 'O': crustDk,
	'v': violet, 'V': violetLt, 't': teal, 'T': tealLt, 'e': stone, 'E': stoneDk, 'q': paper, 'Q': paperDk,
	'u': water, 'U': waterLt, 'c': carrot, 'x': burnt, 'f': fur, 'F': furLt,
}
