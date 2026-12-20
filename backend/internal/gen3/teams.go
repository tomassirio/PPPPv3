package gen3

// emeraldTeams is each Team Aqua and Team Magma trainer in Emerald's gTrainers (0x08310030), by its
// trainer class: TEAM AQUA, AQUA ADMIN, AQUA LEADER (3, 11, 13) and TEAM MAGMA, MAGMA ADMIN, MAGMA
// LEADER (9, 49, 53). TestTeamTrainerROM reads them back from the cartridge. 568 is never fought;
// 514 and 734 (Tabitha and Maxie at the Space Center) are a multi battle: PatchSpaceCenter sets theirs.
var emeraldTeams = func() map[int]string {
	m := map[int]string{}
	for _, t := range []int{2, 3, 4, 5, 6, 7, 8, 10, 14, 16, 17, 18, 19, 20, 21, 23, 24, 25, 26, 27, 28, 30, 32, 33, 34, 192, 193, 567, 569, 596} {
		m[t] = "aqua"
	}
	for _, t := range []int{22, 116, 146, 514, 568, 570, 579, 586, 587, 588, 589, 590, 597, 601, 602, 716, 717, 718, 719, 720, 721, 722, 723, 724, 725, 726, 727, 728, 729, 730, 731, 732, 734} {
		m[t] = "magma"
	}
	return m
}()

// TeamTrainer is the team ("aqua" or "magma") of trainer tid in g, "" for anyone else. Only Emerald:
// in Ruby and Sapphire every team battle is against the other side.
func TeamTrainer(g Game, tid int) string {
	if g != Emerald {
		return ""
	}
	return emeraldTeams[tid]
}
