## 🚦 The Traffic Cop

Traffic Cop is a simple load balancer I built to better understand systems programming in Go. It distributes traffic using a weighted round-robin strategy and runs background health checks to automatically skip dead servers. 
The project was primarily a way to practice writing thread-safe code using mutexes and atomic operations.

## Demo

| Weighted Distribution |
| :---: | 
| <img width="700" height="452" alt="15kSuccess" src="https://github.com/user-attachments/assets/c5e86c58-ba9b-4cb5-8fcf-afad048f5943" /> |
| Running 15,000 requests shows the load balancer honors the weights perfectly (60% / 20% / 20%) | 

| Heavy Stress |
| :---: |
| <img width="697" height="470" alt="heavyStressServerWentDown" src="https://github.com/user-attachments/assets/e003ae91-831a-493f-8078-4436ba92013c" /> | 
| During a heavy stress test, one backend became unstable. The system shifted traffic away from the struggling server and moved it to healthy nodes. The 502 Error indicates the Load Balancer attempted to proxy to a server that died mid-request, proving the upstream error handling works as expected. |

## Learnings

* **Concurrency & Synchronization:** Atomics vs. Mutexes, Readers-Writer Locks, Race Conditions
* **Systems Architecture:** Reverse Proxying in Go, Weighted Algorithm (Pointer Aliasing)
* **Daemon Pattern in Go:** non-blocking background worker
