package main

import( 
	"fmt"
	"sort"
)

func main() {
	phrase := [6]string{"r","o","y","g","b","v"}
	instruction:="obovrbrrorbybvborbybobrrbyoryyorbboyrybyyryvbyvoryyboyrbrvoobyrbroryoyobvvyooybbyvorvryvroororoooobbyvyryvboryyvbyvvorrbbryobooovvvyrvbobryyvbrobrrybbryrovbvoorooyrrborbrobrrbyvrryyrooborvrvrvrrrbryroybbrybyorbvyrrrybybrroyborryoyrboobbyybbyyvooryrrbvvborybyrororovyvvroyboybvovovvbrvvvoybbrrryoryrbyrbroboyorboyvvyrvbrvyrorryoovyrbrrobrrooobybbbbbbyoyorryrrovbyybbbyroobbyryroorvbvrrbboyyyrvbobybvybyyrrorbyyyyboyyybvryvoobvybovobrrrovbovrvoyrvvbyobbyorbbrybbyryyvovobororyrvyrrroyyvbyyorrrrrbyyryyoovvrrovobovoyyrobboyobybvryybyybyrbovooyyvrrrbrrybooybrvyyoryyoroyybvyvorvvbyyoyvovbbyrvbovrbyvoyrvbvvooyoryyrrbbbyobovrvvyoyrrbyyrvvbybvyobovbyyvorobrybbrorrbbbrvorvoyyybryrrrrbrobyyyrbbryvvobbbvybvvbrrbbrrrorrvyrbbrrbrrrbvbvbrbbbyvrorvoyovroyyryyvbbyybvoyybbyrobyobrbvbyybyyryrvbyrbrbrbyorybyyorryybrrbrbvyyvbbvyybvyoobyrvbovborbbyoybrrvyyvbyvrborvrbbbryvyryyoyvrvyrvyyrrybrorovovbvvvobooyvrvbyyoyrybrrobbvybvvvbryobboyrbrbyoyvvvboybrbrbbobybyyrbroyvbyvovrvbvbooovovbryobovrrryoryrybrybbvrvyrbvybrbrobobbyovrbbrrbbbryyorrbbvbyyorvvrrbbbborbovvrovvorooorro" 
 steps_count := 0
	x:=0

/*
	for number:=0; number<len(instruction);number++{
		if phrase[x]==string(instruction[number]){
			steps_count += 6
		}	else {
			for phrase[x]!=string(instruction[number]){
				steps_count++
				x=(x+1)% len(phrase)
			}
		}
	}
	fmt.Println(steps_count)*/

	order := map[rune]int{
		'r':0,
		'v':1,
		'b':2,
		'g':3,
		'y':4,
		'o':5,
	}
	chars := []rune(instruction)
	sort.Slice(chars, func(i, j int) bool{
		return order[chars[i]] < order[chars[j]]
	})

		for number:=0; number<len(chars);number++{
		if phrase[x]==string(chars[number]){
			steps_count += 6
		}	else {
			for phrase[x]!=string(chars[number]){
				steps_count++
				x=(x+1)% len(phrase)
			}
		}
	}
	fmt.Println(steps_count)

}
