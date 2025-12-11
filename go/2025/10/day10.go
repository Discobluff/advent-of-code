package main

import (
	_ "embed"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
)

func parseLine(line string)([]bool, [][]int, []int){
	var split []string = strings.Split(line, " ")
	var target string
	fmt.Sscanf(split[0], "[%s]", &target)
	var targetTab []bool = make([]bool, len(target)-1)
	for i,val := range target{
		if val == '.'{
			targetTab[i] = false
		}
		if val == '#'{
			targetTab[i] = true
		}
	}
	var listButtons [][]int = make([][]int, len(split)-2)
	for j := 1;j<len(split)-1;j++{
		var button string
		fmt.Sscanf(split[j], "(%s)", &button)
		var buttonSplit = strings.Split(button, ",")
		// for _,vald := range buttonSplit{
		// 	println(split[j],vald)
		// }
		listButtons[j-1] = make([]int, len(buttonSplit))
		for i,val := range buttonSplit{
			
			var conv,_ = strconv.Atoi(strings.Replace(val, ")", "", 1))
			listButtons[j-1][i] = conv
		}
	}

	var joltageRequirements string
	fmt.Sscanf(split[len(split)-1], "{%s}", &joltageRequirements)
	var joltageRequirementsSplit = strings.Split(joltageRequirements, ",")
	var joltageRequirementsTab []int = make([]int, len(joltageRequirementsSplit))
	for i,val := range joltageRequirementsSplit{
		var conv,_ = strconv.Atoi(strings.Replace(val, "}", "",1))
		joltageRequirementsTab[i] = conv
	}

	return targetTab,listButtons,joltageRequirementsTab
}

func applyButton(button []int, state []bool)[]bool{
	var newState = make([]bool, len(state))
	copy(newState, state)
	for _,val := range button{
		newState[val] = !newState[val]
	}
	return newState
}

func applyButton2(button []int, state []int,count int)[]int{
	var newState = make([]int, len(state))
	copy(newState, state)
	for _,val := range button{
		newState[val] += count
	}
	return newState
}

func targetReached(target []bool, state []bool)bool{
	for i := range target{
		if target[i] != state[i]{
			return false
		}
	}
	return true
}

func findCombinaisonRec(target []bool, buttons [][]int, state []bool, index int, countButton int)(int,bool){
	if targetReached(target, state){
		return countButton, true
	}
	if index == len(buttons){
		return -1,false
	}
	var res1, ok1 = findCombinaisonRec(target, buttons, state, index+1, countButton)
	var res2, ok2 = findCombinaisonRec(target, buttons, applyButton(buttons[index],state), index+1, countButton+1)
	if ok1 && ok2{
		return min(res1,res2),true
	}
	if !ok1 && !ok2{
		return -1, false
	}
	if ok1{
		return res1, true
	}
	return res2, true
}

func targetReached2(target []int, state []int)bool{
	for i := range target{
		if target[i] != state[i]{
			return false
		}
	}
	return true
}

func impossible(target []int, state []int)bool{
	for i := range target{
		if target[i] < state[i]{
			return true
		}
	}
	return false
}

func findCombinaisonRec2(target []int, buttons [][]int, state []int, index int, countButton int, borneMax int)(int,bool){
	if impossible(target, state){
		return -1, false
	}
	if targetReached2(target, state){
		return countButton, true
	}
	if index == len(buttons){
		return -1,false
	}
	var res []int
	var ok []bool
	for i:=0;i<borneMax;i++{
		var newRes, newOk = findCombinaisonRec2(target, buttons, applyButton2(buttons[index], state, i), index+1, countButton+i, borneMax)
		res = append(res, newRes)
		ok  =append(ok, newOk)
	}
	var ress int = -1
	for i,val := range res{
		if ok[i]{
			if ress == -1 || val < ress{
				ress = val
			}
		}
	}
	return ress,true
}

func printTab(tab []bool){
	println("Print new tab!")
	for _,val := range tab{
		println(val)
	}
}

func printTabInt(tab []int){
	println("Tab int")
	for _,val := range tab{
		println(val)
	}
}

func findCombinaison(target []bool, buttons [][]int)int{
	var start []bool = make([]bool, len(target))
	var res,_ = findCombinaisonRec(target, buttons, start, 0,0)
	return res
}

func findCombinaison2(target []int, buttons [][]int)int{
	var start []int = make([]int, len(target))
	var res,_ = findCombinaisonRec2(target, buttons, start, 0,0,slices.Max(target))
	return res
}

func part1(input string) int {
	var lines = strings.Split(strings.TrimSuffix(input, "\n"), "\n")
	var res int
	for _,line := range lines{
		var target, buttons, _ = parseLine(line)
		var combinaison = findCombinaison(target, buttons)
		res += combinaison
	}
	return res
}

func main() {
	input, _ := os.ReadFile("input.txt")
	fmt.Println("--2025 day 10 solution--")
	start := time.Now()
	fmt.Println("part1 : ", part1(string(input)))
	fmt.Println(time.Since(start))
}
