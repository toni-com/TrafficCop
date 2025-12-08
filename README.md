## 🚦 The Traffic Cop

Traffic Cop is a simple load balancer I built to better understand systems programming in Go. It distributes traffic using a weighted round-robin strategy and runs background health checks to automatically skip dead servers. 
The project was primarily a way to practice writing thread-safe code using mutexes and atomic operations.


## Demo

| Weighted Distribution | Heavy Stress |
| :---: | :---: |
| *Running 15,000 requests shows the load balancer honors the weights perfectly (60% / 20% / 20%)* | *One backend became unstable, so traffic was redirected to healthy nodes. The 502 error confirms proper upstream failure handling.* |
| <img width="700" alt="15kSuccess" src="https://github.com/user-attachments/assets/c5e86c58-ba9b-4cb5-8fcf-afad048f5943" style="border-radius:10px; border:1px solid #333; box-shadow: 0 8px 20px rgba(0,0,0,0.3);" /> | <img width="700" alt="heavyStressServerWentDown" src="https://github.com/user-attachments/assets/e003ae91-831a-493f-8078-4436ba92013c" style="border-radius:10px; border:1px solid #333; box-shadow: 0 8px 20px rgba(0,0,0,0.3);" /> |


## Learnings

* **Concurrency & Synchronization:** Atomics vs. Mutexes, Readers-Writer Locks, Race Conditions
* **Systems Architecture:** Reverse Proxying in Go, Weighted Algorithm (Pointer Aliasing)
* **Daemon Pattern in Go:** non-blocking background worker
