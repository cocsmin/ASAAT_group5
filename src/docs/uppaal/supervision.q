//no deadlock
A[] not deadlock

//T-RC1: a silent node is known to MON within DEADAFTER (<= DETECT)
A[] (Node.Down && MON.Watching) imply t <= DEADAFTER

//T-RC1: and within the 15 s of THM-REQ-72
A[] (Node.Down && MON.Watching) imply t <= DETECT

//T-RC2: node back within 60 s
A[] (Env.Faulted && !Node.Online) imply t <= RESTORE

//MON never has to escalate
A[] not MON.Escalated

//a fault is reachable
E<> Node.Down

//recovery is reachable
E<> (Env.Faulted && Node.Online)

//every failure ends in recovery (leads-to)
Node.Down --> Node.Online

//a freeze is recovered by the supervisor, nobody unpauses it: back within DEADAFTER + RESTARTAFTER + RDMAX + 1
A[] (froze && !Node.Online) imply t <= DEADAFTER + RESTARTAFTER + RDMAX + 1

//a frozen node always comes back (leads-to)
froze && Node.Down --> Node.Online

//recovery after a freeze is reachable
E<> (froze && Node.Online)
