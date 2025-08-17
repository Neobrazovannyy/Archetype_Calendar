package main

import (
	"image/color"
	"time"
	"strconv"
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	// "fyne.io/fyne/v2/widget"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/container"
)

func main() {
	myApp := app.New()
	fmt.Println("Run dev")
	myWindow := myApp.NewWindow("Archetype Calendar")
	// var container_all_month *fyne.Container = container.NewVBox()

	var container_month *fyne.Container = container.NewGridWithColumns(7)
	SetDaysInMonth(container_month)

	// container_all_month.Add(
	// 	container.New(layout.NewGridWrapLayout(fyne.NewSize(550, 550)),
	// 		container_all_month,
	// 	),
	// )
	

	myWindow.SetContent(container_month)
	myWindow.ShowAndRun()
}


func SetDaysInMonth(container_month *fyne.Container){
	arr_month := map[string]int{
		"Mon": 0, 
		"Tue": 1, 
		"Wed": 2,
		"Thu": 3,
		"Fri": 4,
		"Sat": 5,
		"Sun": 6,
	}
	var time_now time.Time = time.Now()

	var first_day time.Time = time.Date(
		time_now.Year(),
		time_now.Month(),
		1, 0, 0, 0, 0,
		time_now.Location(),
	)

	var last_day time.Time = time.Date(
		time_now.Year(),
		time_now.Month()+1,
		-1, 0, 0, 0, 0,
		time_now.Location(),
	)
	
	var first_day_name string = first_day.Format("Mon")
	// var month_name string = first_day.Format("December")
	last_day_number, _ := strconv.Atoi(last_day.Format("02.01.2006")[0:2])

	for key, val := range(arr_month) {
		if(key==first_day_name){
			for range(val){
				container_month.Add(layout.NewSpacer())
			}
			break
		}
	}

	// modify: Remove invested objects
	for day_number:=1; day_number<=last_day_number; day_number++{
		container_month.Add(container.New(layout.NewGridWrapLayout(fyne.NewSize(90, 90)),
			container.NewHBox(
				container.New(layout.NewGridWrapLayout(fyne.NewSize(60, 90)),
					canvas.NewText(strconv.Itoa(day_number), color.Black),
				),
				container.New(layout.NewGridWrapLayout(fyne.NewSize(30, 90)),
					container.NewVBox(
						container.NewVScroll(container.NewVBox(
						canvas.NewText("1", color.Black),
						canvas.NewText("2", color.Black),
						canvas.NewText("3", color.Black))),
						container.New(layout.NewGridWrapLayout(fyne.NewSize(30, 30)), canvas.NewText("+", color.Black),),
					),
				),
			),
		))
	}
}