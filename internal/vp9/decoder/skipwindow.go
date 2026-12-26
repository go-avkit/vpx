package decoder

// clearSkipWindow zeroes an entropy-context window. A window is as wide as a plane block in 4x4
// units, so 1, 2, 4, 8 or 16 bytes: one store each. libvpx dec_reset_skip_context uses memset.
func clearSkipWindow(w []uint8) {
	switch len(w) {
	case 1:
		w[0] = 0
	case 2:
		*(*[2]uint8)(w) = [2]uint8{}
	case 4:
		*(*[4]uint8)(w) = [4]uint8{}
	case 8:
		*(*[8]uint8)(w) = [8]uint8{}
	case 16:
		*(*[16]uint8)(w) = [16]uint8{}
	default:
		clear(w)
	}
}
