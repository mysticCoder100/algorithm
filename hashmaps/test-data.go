package hashmaps

var intersectionTestData = []struct {
	name     string
	arr1     []int
	arr2     []int
	expected []int
}{
	{
		name:     "standard overlap",
		arr1:     []int{1, 2, 3, 4, 5},
		arr2:     []int{0, 2, 4, 6, 8},
		expected: []int{2, 4},
	},
	{
		name:     "no common elements",
		arr1:     []int{1, 3, 5},
		arr2:     []int{2, 4, 6},
		expected: []int{},
	},
	{
		name:     "identical slices",
		arr1:     []int{10, 20, 30},
		arr2:     []int{10, 20, 30},
		expected: []int{10, 20, 30},
	},
	{
		name:     "first slice empty",
		arr1:     []int{},
		arr2:     []int{1, 2, 3},
		expected: []int{},
	},
	{
		name:     "second slice empty",
		arr1:     []int{1, 2, 3},
		arr2:     []int{},
		expected: []int{},
	},
	{
		name:     "both slices nil",
		arr1:     nil,
		arr2:     nil,
		expected: []int{},
	},
	{
		name:     "negative numbers and zero",
		arr1:     []int{-5, -2, 0, 3},
		arr2:     []int{-2, 0, 1, 7},
		expected: []int{-2, 0},
	},
	{
		name:     "duplicates in second slice",
		arr1:     []int{1, 2, 3},
		arr2:     []int{2, 2, 2, 4},
		expected: []int{2},
	},
	{
		name:     "duplicates in first slice",
		arr1:     []int{2, 2, 3, 2},
		arr2:     []int{1, 2, 4},
		expected: []int{2},
	},
	{
		name:     "single element match",
		arr1:     []int{42},
		arr2:     []int{99, 42, 100},
		expected: []int{42},
	},
}

var duplicateTestData = []struct {
	name     string
	input    []byte
	wantByte byte
	wantErr  bool
}{
	{
		name:     "standard duplicate in middle",
		input:    []byte("abca"),
		wantByte: 'a',
		wantErr:  false,
	},
	{
		name:     "first repeated element is not the first element",
		input:    []byte("abcdefc"),
		wantByte: 'c',
		wantErr:  false,
	},
	{
		name:     "multiple duplicates returns earliest second occurrence",
		input:    []byte("abcbda"),
		wantByte: 'b', // 'b' finishes its second appearance before 'a' repeats
		wantErr:  false,
	},
	{
		name:     "adjacent duplicate pair",
		input:    []byte("xx"),
		wantByte: 'x',
		wantErr:  false,
	},
	{
		name:     "no duplicates returns error",
		input:    []byte("abcdef"),
		wantByte: '0',
		wantErr:  true,
	},
	{
		name:     "single element returns error",
		input:    []byte("z"),
		wantByte: '0',
		wantErr:  true,
	},
	{
		name:     "empty slice returns error",
		input:    []byte{},
		wantByte: '0',
		wantErr:  true,
	},
	{
		name:     "nil slice returns error",
		input:    nil,
		wantByte: '0',
		wantErr:  true,
	},
	{
		name:     "case sensitivity distinction",
		input:    []byte("aAbBcCA"),
		wantByte: 'A',
		wantErr:  false,
	},
	{
		name:     "raw non-ASCII byte values",
		input:    []byte{0x01, 0xFF, 0x7F, 0xFF, 0x01},
		wantByte: 0xFF,
		wantErr:  false,
	},
}
