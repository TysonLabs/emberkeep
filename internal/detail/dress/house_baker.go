package dress

// The baker's house: the study's front. A bench with the cat asleep on
// it, the day's loaves, a basket and a barrel; and the sign of a loaf.
func init() {
	houseIs("the baker's house", houseOwn{
		sign: "sign_bread",
		kit: map[int][]houseProp{
			-4: {{"bench", 8, 0, 0, 0, 1}, {"cat_sleeping", 2, 10, 5, 0, 1}},
			+1: {{"crate_loaves", 8, 0, 7, 0, 1}},
			+2: {{"basket", 10, 0, 5, 0, 0}},
			+3: {{"barrel", 8, 0, 8, 1, 1}},
		},
	})
}
