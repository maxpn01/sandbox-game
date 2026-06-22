package main

import (
	"strconv"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const (
	floorThickness  = float32(0.3)
	floorTop        = floorThickness / 2
	wallHeight      = float32(2.5)
	wallThickness   = float32(0.2)
	doorWidth       = float32(4)
	mainRoomWidth   = float32(30)
	mainRoomDepth   = float32(12)
	sideRoomWidth   = float32(12)
	sideRoomDepth   = float32(12)
	corridorWidth   = float32(6)
	roomRowsPerSide = 2
)

type Room struct {
	Name string
	Pos  rl.Vector3
	Size rl.Vector3
}

type Solid struct {
	Pos   rl.Vector3
	Size  rl.Vector3
	Color rl.Color
}

type Station struct {
	MainRoom Room
	Rooms    []Room
	Floors   []Room
	Solids   []Solid
}

func NewStation() Station {
	mainRoom := Room{
		Name: "Main room",
		Pos:  rl.NewVector3(0, 0, 0),
		Size: rl.NewVector3(mainRoomWidth, floorThickness, mainRoomDepth),
	}

	rooms := buildSideRooms()
	corridors := buildCorridors()

	floors := make([]Room, 0, len(rooms)+len(corridors)+1)
	floors = append(floors, mainRoom)
	floors = append(floors, corridors...)
	floors = append(floors, rooms...)

	solids := make([]Solid, 0, len(rooms)*5)
	for _, room := range rooms {
		solids = append(solids, roomWalls(room)...)
	}

	return Station{
		MainRoom: mainRoom,
		Rooms:    rooms,
		Floors:   floors,
		Solids:   solids,
	}
}

func buildSideRooms() []Room {
	roomSize := rl.NewVector3(sideRoomWidth, floorThickness, sideRoomDepth)
	roomX := corridorWidth/2 + sideRoomWidth/2
	firstRoomZ := mainRoomDepth/2 + sideRoomDepth/2
	rooms := make([]Room, 0, roomRowsPerSide*4)

	for row := 0; row < roomRowsPerSide; row++ {
		distance := firstRoomZ + float32(row)*sideRoomDepth
		number := row + 1
		rooms = append(rooms,
			Room{Name: "Upper left " + rowName(number), Pos: rl.NewVector3(-roomX, 0, -distance), Size: roomSize},
			Room{Name: "Upper right " + rowName(number), Pos: rl.NewVector3(roomX, 0, -distance), Size: roomSize},
			Room{Name: "Lower left " + rowName(number), Pos: rl.NewVector3(-roomX, 0, distance), Size: roomSize},
			Room{Name: "Lower right " + rowName(number), Pos: rl.NewVector3(roomX, 0, distance), Size: roomSize},
		)
	}

	return rooms
}

func buildCorridors() []Room {
	corridorDepth := sideRoomDepth * roomRowsPerSide
	corridorOffset := mainRoomDepth/2 + corridorDepth/2
	corridorSize := rl.NewVector3(corridorWidth, floorThickness, corridorDepth)

	return []Room{
		{Name: "Upper corridor", Pos: rl.NewVector3(0, 0, -corridorOffset), Size: corridorSize},
		{Name: "Lower corridor", Pos: rl.NewVector3(0, 0, corridorOffset), Size: corridorSize},
	}
}

func rowName(row int) string {
	return strconv.Itoa(row)
}

func roomWalls(room Room) []Solid {
	wallY := floorTop + wallHeight/2
	sideSegmentLength := (room.Size.Z - doorWidth) / 2
	sideSegmentOffset := doorWidth/2 + sideSegmentLength/2
	innerX := room.Pos.X
	outerX := room.Pos.X

	if room.Pos.X < 0 {
		innerX += room.Size.X / 2
		outerX -= room.Size.X / 2
	} else {
		innerX -= room.Size.X / 2
		outerX += room.Size.X / 2
	}

	walls := []Solid{
		// The outside wall has no opening.
		{
			Pos:   rl.NewVector3(outerX, wallY, room.Pos.Z),
			Size:  rl.NewVector3(wallThickness, wallHeight, room.Size.Z),
			Color: rl.DarkPurple,
		},
		// The room's north and south walls.
		{
			Pos:   rl.NewVector3(room.Pos.X, wallY, room.Pos.Z-room.Size.Z/2),
			Size:  rl.NewVector3(room.Size.X, wallHeight, wallThickness),
			Color: rl.DarkPurple,
		},
		{
			Pos:   rl.NewVector3(room.Pos.X, wallY, room.Pos.Z+room.Size.Z/2),
			Size:  rl.NewVector3(room.Size.X, wallHeight, wallThickness),
			Color: rl.DarkPurple,
		},
		// Two inner wall sections leave a doorway into the corridor.
		{
			Pos:   rl.NewVector3(innerX, wallY, room.Pos.Z-sideSegmentOffset),
			Size:  rl.NewVector3(wallThickness, wallHeight, sideSegmentLength),
			Color: rl.DarkPurple,
		},
		{
			Pos:   rl.NewVector3(innerX, wallY, room.Pos.Z+sideSegmentOffset),
			Size:  rl.NewVector3(wallThickness, wallHeight, sideSegmentLength),
			Color: rl.DarkPurple,
		},
	}

	return walls
}

func (s Station) PlayerSpawnPoint() rl.Vector3 {
	return rl.NewVector3(
		s.MainRoom.Pos.X+s.MainRoom.Size.X/4,
		s.MainRoom.Pos.Y+s.MainRoom.Size.Y/2+playerBottomOffset,
		s.MainRoom.Pos.Z,
	)
}

func (s Station) Draw() {
	for _, floor := range s.Floors {
		color := rl.Gray
		if floor.Name == s.MainRoom.Name {
			color = rl.DarkGray
		} else if floor.Name == "Upper corridor" || floor.Name == "Lower corridor" {
			color = rl.DarkBlue
		}
		drawRoomFloor(floor, color)
	}

	for _, solid := range s.Solids {
		rl.DrawCubeV(solid.Pos, solid.Size, solid.Color)
		rl.DrawCubeWiresV(solid.Pos, solid.Size, rl.Black)
	}
}

func drawRoomFloor(room Room, color rl.Color) {
	rl.DrawCubeV(room.Pos, room.Size, color)
	rl.DrawCubeWiresV(room.Pos, room.Size, rl.Black)
}

func (s Station) FloorHeightAt(x, z float32) (float32, bool) {
	for _, floor := range s.Floors {
		halfX := floor.Size.X / 2
		halfZ := floor.Size.Z / 2
		if x >= floor.Pos.X-halfX && x <= floor.Pos.X+halfX &&
			z >= floor.Pos.Z-halfZ && z <= floor.Pos.Z+halfZ {
			return floor.Pos.Y + floor.Size.Y/2, true
		}
	}
	return 0, false
}
