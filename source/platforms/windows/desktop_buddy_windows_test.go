package main

import (
 "testing"
 "time"
)
func TestDesktopBuddyQueueDuration(t *testing.T){
 now:=time.Unix(100,0)
 waiting:=buddyMessage{Title:"Next",Seconds:20}
 active:=buddyMessage{Title:"First",Seconds:10}
 startBuddyCountdown(&active,now)
 if !active.Until.Equal(now.Add(10*time.Second))||!waiting.Until.IsZero(){t.Fatal(active,waiting)}
 queue:=pruneBuddyQueue([]buddyMessage{active,waiting},now.Add(11*time.Second))
 if len(queue)!=1||queue[0].Title!="Next"||!queue[0].Until.IsZero(){t.Fatal(queue)}
 startBuddyCountdown(&queue[0],now.Add(11*time.Second))
 if !queue[0].Until.Equal(now.Add(31*time.Second)){t.Fatal(queue)}
 permanent:=buddyMessage{}
 startBuddyCountdown(&permanent,now)
 if !permanent.Until.IsZero(){t.Fatal("default must stay visible")}
}

func TestBuddyInAppKeepsSpecialMessagesOnDesktop(t *testing.T) {
	for title, want := range map[string]bool{"Deine Druckserie": true, "Serie gerettet!": true, "Wartung prüfen": false, "itzStats · Update verfügbar": false, "Buddy · Testbenachrichtigung": false} {
		if buddyInApp(title) != want {
			t.Fatal(title)
		}
	}
}
