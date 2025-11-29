# My-Load-Tester

current ideas
- mini load tester
- chat server 
- worker pool

learnings:
- tcp: transmission control protocol is the connection needed to deliver stuff so like amazon. Handshake: establish connection between client and server. Eg. Hey are you there. Yes I am. Ok lets talk
- tls: transport layer security encrypts http. It's like protection against attackers for tcp deliveries. 
- Http: language spoken over tcp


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
  
