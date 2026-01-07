# My-Load-Tester

## 🎥 Demo

https://github.com/user-attachments/assets/c0851ea2-dc72-4077-bc7c-f92364a25cbf

learnings:
- tcp: transmission control protocol is the connection needed to deliver stuff so like amazon. Handshake: establish connection between client and server. Eg. Hey are you there. Yes I am. Ok lets talk
- tls: transport layer security encrypts http. It's like protection against attackers for tcp deliveries. 
- Http: language spoken over tcp
- Process: kitchen, equipment, ingredients
- Thread: Chef cooking a dish
- Waitgroups: head waiter watching over chefs
- Goroutines: lightweight chefs
- Mutex: mutual exclusion. Ensures only one chef can access sugar at a time
- Lock: mechanism to ensure only one thread accesses someting at a time
- Deadlock: Everything stops forever. No rules are broken but chefs cant get what they need. Eg. chef a has pepper and chef b has salt and they wont let go until they get the other -> deadlock.
- Race condition: Instance in which all the chefs go to fridge at same time
- Channels: conveyor belt where chefs can add or take stuff off without touching the same thing at the same time

Next steps:
- add a rate limiter
- add multiple http methods (get, post, put, delete)
- add concurrency controls (max inflights request)
- add error breakdown (http 400/500/timeout/conn refused/etc)
- add csv or json export
- print each api with stats

Features:
- Success/Fail
- AVG/MIN/MAX
- P50/P90/P95/P99
- concurrent model
  
