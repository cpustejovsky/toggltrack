package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strconv"
	"text/tabwriter"
	"time"

	"github.com/cpustejovsky/track/flags"
)

var (
	ideal       = flags.Int("ideal", "IDEAL", 250, "The ideal amount of minutes you want to fill today")
	lapLength   = flags.Int("lapLength", "LAP_LENGTH", 25, "how long you want to set a lap to (must divide ideal length)")
	seeprogress = flags.Bool("goal", "GOAL", false, "whether to see the total laps and laps completed")
)

func argsToFloats(args ...string) []int {
	nums := make([]int, len(args))
	for i, arg := range args {
		x, err := strconv.Atoi(arg)
		if err != nil {
			log.Println(err)
			os.Exit(1)
		}
		nums[i] = x
	}
	return nums
}

func main() {
	flag.Parse()
	args := flag.Args()
	if len(args) < 1 {
		log.Println("please provide minutes")
		os.Exit(1)
	}
	if *ideal%*lapLength != 0 {
		log.Printf("%d is not divisible by %d\n", *ideal, *lapLength)
		os.Exit(1)
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 1, ' ', tabwriter.AlignRight|tabwriter.Debug)
	defer w.Flush()
	//Parse arguments
	nums := argsToFloats(args...)
	current := nums[0]
	if !*seeprogress {
		fmt.Fprintf(w, "\tMinutes Worked\t%d\t\n", current)
		return
	}
	// output.OutputStats(w, *ideal, current)
	minLeft := *ideal - current
	split := *ideal / *lapLength
	laps := current / *lapLength

	now := time.Now()
	end := time.Date(now.Year(), now.Month(), now.Day(), 15, 0, 0, 0, now.Location())
	timeLeft := end.Sub(now).Minutes()
	if current >= *ideal {
		fmt.Println("You did it!")
		fmt.Fprintf(w, "\tMinutes Worked\t%d\t\n", current)
		return
	}
	if timeLeft >= float64(minLeft) {
		fmt.Println("you have time to hit your goal")
	} else {

		fmt.Println("you don't have enough time to hit your goal; do the best you can or stay up later.")
	}
	fmt.Printf("%d Laps %d minutes each\n", int(split), *lapLength)
	if *seeprogress {
		fmt.Fprintf(w, "\tMinutes Worked\t%d\t\n", current)
		fmt.Fprintf(w, "\tMinutes Left\t%d\t\n", *ideal-current)

	} else if current > *ideal {
		minLeft *= -1
		fmt.Printf("you've done %dhr %dm of extra work!\n",
			int(minLeft)/60, int(minLeft)%60)
	} else {
		fmt.Fprintf(w, "\tNext Lap\t%d\t\n", int(laps+1))
		fmt.Fprintf(w, "\tTime Left\t%d\t\n", int(((laps+1)*(*lapLength))-current))
	}
}
