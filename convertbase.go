package piscine

import (
	"fmt"
	"os"
)

// =============================================================================
//  SUDOKU SOLVER — Go Implementation
//  Algorithm: Recursive Backtracking
//
//  How to run:
//    go run . ".96.4...1" "1...6...4" "5.481.39." "..795..43" \
//             ".3..8...." "4.5.23.18" ".1.63..59" ".59.7.83." "..359...7"
// =============================================================================

func main() {
	// ── Step 1: Validate argument count ──────────────────────────────────────
	// os.Args[0] is the program name, os.Args[1..9] are the 9 puzzle rows.
	// So we expect exactly 10 total items.
	if len(os.Args) != 10 {
		fmt.Println("Error")
		return
	}

	// ── Step 2: Parse arguments into a 9×9 integer grid ──────────────────────
	// We represent empty cells as 0, and given cells as their digit value (1–9).
	var grid [9][9]int

	for row, arg := range os.Args[1:] {
		// Each argument must be exactly 9 characters (one per column)
		if len(arg) != 9 {
			fmt.Println("Error")
			return
		}

		for col, character := range arg {
			if character == '.' {
				// A dot means the cell is empty — store as 0
				grid[row][col] = 0
			} else if character >= '1' && character <= '9' {
				// Convert the character digit to an integer.
				// In Go, characters are numbers (ASCII). '3' is 51, '0' is 48.
				// So '3' - '0' = 51 - 48 = 3. This gives us the actual digit.
				grid[row][col] = int(character - '0')
			} else {
				// Any other character (letters, 0, symbols) is invalid
				fmt.Println("Error")
				return
			}
		}
	}

	// ── Step 3: Check the given cells don't already break Sudoku rules ────────
	if !isValidGrid(grid) {
		fmt.Println("Error")
		return
	}

	// ── Step 4: Solve the puzzle ──────────────────────────────────────────────
	// We pass a pointer so the solver modifies the actual grid, not a copy.
	if !solve(&grid) {
		fmt.Println("Error")
		return
	}

	// ── Step 5: Print the solved grid ────────────────────────────────────────
	// Each row on its own line, numbers separated by spaces.
	for _, row := range grid {
		for col, value := range row {
			if col > 0 {
				fmt.Print(" ")
			}
			fmt.Print(value)
		}
		fmt.Println()
	}
}

// =============================================================================
//  isValidGrid — Pre-validation
//
//  Before we try to solve, make sure the clues (given numbers) don't already
//  violate Sudoku rules. We check all three region types:
//    • 9 rows
//    • 9 columns
//    • 9 three-by-three boxes
// =============================================================================

func isValidGrid(grid [9][9]int) bool {
	// ── Check every row ───────────────────────────────────────────────────────
	for row := 0; row < 9; row++ {
		if hasDuplicate(getRow(grid, row)) {
			return false
		}
	}

	// ── Check every column ────────────────────────────────────────────────────
	for col := 0; col < 9; col++ {
		if hasDuplicate(getColumn(grid, col)) {
			return false
		}
	}

	// ── Check every 3×3 box ───────────────────────────────────────────────────
	// There are 9 boxes arranged in a 3×3 pattern of boxes.
	// boxRow and boxCol identify which box we're looking at (0, 1, or 2 each).
	for boxRow := 0; boxRow < 3; boxRow++ {
		for boxCol := 0; boxCol < 3; boxCol++ {
			if hasDuplicate(getBox(grid, boxRow, boxCol)) {
				return false
			}
		}
	}

	return true // All regions are clean — the grid is valid
}

// hasDuplicate checks a slice of 9 values for any repeated non-zero number.
// Zero means "empty cell" so we skip zeros.
func hasDuplicate(values [9]int) bool {
	// seen[n] = true means we've already encountered the number n
	var seen [10]bool // size 10 so we can index by digit value (1–9)

	for _, value := range values {
		if value == 0 {
			continue // Empty cell — skip it
		}
		if seen[value] {
			return true // We've seen this number before — duplicate!
		}
		seen[value] = true
	}

	return false // No duplicates found
}

// getRow returns all 9 values in a given row.
func getRow(grid [9][9]int, row int) [9]int {
	return grid[row]
}

// getColumn returns all 9 values in a given column.
func getColumn(grid [9][9]int, col int) [9]int {
	var values [9]int
	for row := 0; row < 9; row++ {
		values[row] = grid[row][col]
	}
	return values
}

// getBox returns all 9 values in a 3×3 box.
// boxRow and boxCol are box coordinates (0, 1, or 2), not cell coordinates.
//
//	Example: boxRow=1, boxCol=2 → the middle-right box (rows 3–5, cols 6–8)
func getBox(grid [9][9]int, boxRow, boxCol int) [9]int {
	var values [9]int
	index := 0

	// Convert box coordinates to the starting cell coordinates of the box
	startRow := boxRow * 3
	startCol := boxCol * 3

	for r := startRow; r < startRow+3; r++ {
		for c := startCol; c < startCol+3; c++ {
			values[index] = grid[r][c]
			index++
		}
	}
	return values
}

// =============================================================================
//  solve — The Recursive Backtracking Algorithm
//
//  This is the heart of the program.
//
//  The idea:
//    1. Find the next empty cell (value == 0).
//    2. If there are no empty cells, the puzzle is completely solved!
//    3. Otherwise, try placing each number 1–9 in that cell.
//    4. For each number, check if it's safe to place (no conflicts).
//    5. If safe, place the number and RECURSE — try to solve the rest.
//    6. If the recursion succeeds, we're done!
//    7. If it fails (dead end), UNDO the placement and try the next number.
//    8. If no number works, return false — backtrack to the previous call.
//
//  Returns true if the puzzle was solved, false if it's unsolvable.
// =============================================================================

func solve(grid *[9][9]int) bool {
	// Find the next empty cell by scanning top-left to bottom-right
	for row := 0; row < 9; row++ {
		for col := 0; col < 9; col++ {

			// Skip cells that are already filled
			if grid[row][col] != 0 {
				continue
			}

			// We found an empty cell — try placing each digit 1 through 9
			for candidate := 1; candidate <= 9; candidate++ {
				if isSafe(grid, row, col, candidate) {
					// ✅ This candidate doesn't break any rule — place it
					grid[row][col] = candidate

					// Recurse: try to solve the rest of the grid
					if solve(grid) {
						return true // Everything worked out — puzzle solved!
					}

					// ❌ The recursion failed — this candidate led to a dead end.
					// BACKTRACK: undo the placement and try the next candidate.
					grid[row][col] = 0
				}
			}

			// We tried all 9 digits and none worked for this cell.
			// Signal failure to the caller so it can backtrack.
			return false
		}
	}

	// We scanned the entire grid and found no empty cells.
	// That means every cell is filled correctly — the puzzle is SOLVED!
	return true
}

// =============================================================================
//  isSafe — Constraint Checker
//
//  Answers the question: "Can I place 'number' at grid[row][col]?"
//
//  A placement is safe if 'number' does not already appear in:
//    • The same row
//    • The same column
//    • The same 3×3 box
// =============================================================================

func isSafe(grid *[9][9]int, row, col, number int) bool {
	// ── Check the row ─────────────────────────────────────────────────────────
	for c := 0; c < 9; c++ {
		if grid[row][c] == number {
			return false // This number is already in the row
		}
	}

	// ── Check the column ──────────────────────────────────────────────────────
	for r := 0; r < 9; r++ {
		if grid[r][col] == number {
			return false // This number is already in the column
		}
	}

	// ── Check the 3×3 box ─────────────────────────────────────────────────────
	// Find the top-left corner of the box this cell belongs to.
	// Integer division (/) truncates, giving us 0, 3, or 6.
	//   Examples:
	//     row=0 → (0/3)*3 = 0    row=4 → (4/3)*3 = 3    row=7 → (7/3)*3 = 6
	boxStartRow := (row / 3) * 3
	boxStartCol := (col / 3) * 3

	for r := boxStartRow; r < boxStartRow+3; r++ {
		for c := boxStartCol; c < boxStartCol+3; c++ {
			if grid[r][c] == number {
				return false // This number is already in the 3×3 box
			}
		}
	}

	// Passed all three checks — safe to place!
	return true
}
