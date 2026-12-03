package day03

import "testing"

func TestPart1Examples(t *testing.T) {
	for _, example := range []struct{ grid, want string }{
		{"#...#\n.....\n.....\n.....\n#...#", "1"},
		{".#..#\n.....\n.....\n.#..#\n.....", "1"},
		{".....\n.....\n.##..\n.##..\n.....", "1"},
		{"#.###\n.##.#\n##.##\n.#.#.\n.##.#", "1"},
		{"#..#\n.##.\n.##.\n#..#", "2"},
		{"#...#\n.....\n..#.#\n.....\n#.#.#", "2"},
		{"#...#..\n.......\n..#...#\n.......\n#...#..\n.......\n..#...#", "2"},
		{".##..\n.##.#\n.....\n#.##.\n..##.", "2"},
		{"#.#.#\n.....\n#.#.#\n.....\n#.#.#", "5"},
		{"#####\n#####\n#####\n#####\n#####", "30"},
	} {
		got, _, err := Solve(example.grid)
		if err != nil || got != example.want {
			t.Errorf("map:\n%s\ngot %q, err %v, want %q", example.grid, got, err, example.want)
		}
	}
}

func TestPart2Examples(t *testing.T) {
	for _, example := range []struct{ grid, want string }{
		{"#...#\n.....\n.....\n.....\n#...#", "1"},
		{".#...\n....#\n.....\n#....\n...#.", "1"},
		{"..#..\n.....\n#...#\n.....\n..#..", "1"},
		{"....#..\n.......\n#......\n.......\n......#\n.......\n..#....", "1"},
		{"#..#..#\n.......\n.......\n#..#..#\n.......\n.......\n#..#..#", "6"},
		{"..#....\n....#..\n.#....#\n...#...\n#....#.\n..#....\n....#..", "6"},
		{"#.###\n.##.#\n##.##\n.#.#.\n.##.#", "5"},
		{"#######\n#######\n#######\n#######\n#######\n#######\n#######", "196"},
	} {
		_, got, err := Solve(example.grid)
		if err != nil || got != example.want {
			t.Errorf("map:\n%s\ngot %q, err %v, want %q", example.grid, got, err, example.want)
		}
	}
}
