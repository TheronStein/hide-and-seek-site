---
title: How do you test 3,000 routes in one room?
summary: A small test map makes it easier to spot mistakes in the original Doom mod’s navigation code.
tags: [Doom, Bots]
---

Start with four walls and a player spawn. Give the seeker a destination on the other side of the room. Once it arrives, change both the starting point and the goal.

The [Doom Hide and Seek navigation tests](https://github.com/TheronStein/doom-hide-and-seek) build a 768 by 512 unit room in a temporary directory. The builder divides its floor into 96 reachable cells across four regions. The test then replays 3,000 trips with a fixed random seed, so a failed route can be run again.

That room makes missing connections easy to spot. It leaves open some of the hardest questions in a real round. Should a seeker follow a hider up a ledge, or cover the exit while a teammate climbs?

Read about [the original Doom mod](/the-original-mod).
