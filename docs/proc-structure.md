# /proc/ virtual filesystem structure

```bash
/proc/
    meminfo # Memory stats
    stat # CPU stats
```

## Memory

```bash
cat /proc/meminfo
MemTotal:       15093396 kB # Total usable physical RAM
MemFree:         5476908 kB # Total idle RAM
MemAvailable:   10074088 kB # Total mem available for new applications (primary stat)
Buffers:          226096 kB # Temporary storage for raw disk blocks
Cached:          3528464 kB # Storage for recently used files
```

## CPU

```bash
cat /proc/stat
cpu  465830 2286 217878 15457226 10199 0 9009 0 0 0
cpu0 41104 22 22416 1270455 1107 0 8491 0 0 0
cpu1 12740 6 10636 1318380 768 0 282 0 0 0
cpu2 93502 801 40586 1202666 1020 0 147 0 0 0
cpu3 42294 181 17001 1289309 553 0 20 0 0 0
cpu4 46480 15 24287 1272331 1266 0 35 0 0 0
cpu5 11200 4 5474 1334994 496 0 10 0 0 0
cpu6 90800 941 37167 1211014 940 0 3 0 0 0
cpu7 43863 288 15120 1289801 596 0 10 0 0 0
cpu8 38511 13 20573 1286289 1242 0 3 0 0 0
cpu9 9501 2 4591 1338123 518 0 1 0 0 0
cpu10 28115 6 16140 1302779 1252 0 2 0 0 0
cpu11 7716 2 3882 1341079 435 0 1 0 0 0
intr 72673858 142 20 0 0 0 0 0 1 0 397148 0 1105 132 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 1 1 1 0 0 0 705 0 164470 0 547 0 0 0 0 1 0 0 0 20457 9805 11457 17522 6447 11446 4718 15177 6276 9476 4521 9335 5262 0 0 0 354 1885 469171 1475444 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0
ctxt 86177738
btime 1780191214
processes 159178
procs_running 4
procs_blocked 0
softirq 24676288 164910 2801225 7 476925 31506 0 37567 11758012 277 9405859



'cpu': Aggregate time of all CPU cores. 'cpu0': time of a single core
Columns:
cpu user nice system idle iowait irq softirq

Total CPU time spent working: totalWork = user + nice + system + irq + softirq
Total CPU time spent idle: totalIdle = idle + iowait
Total CPU time spend: totalTime = totalWork + totalIdle

Two snapshots: totalTime1, totalTime2
d_totalTime = totalTime2 - totalTime1
d_totalIdle = totalIdle2 - totalIdle1

CPU utilization % = (1 - d_totalIdle/d_totalTime) * 100
```

## Disk

/proc/diskstats provide disk statistics for every storage device on the system
```bash
rajsekhar@thinkpad:~$ cat /proc/diskstats
   7       0 loop0 14 0 34 0 0 0 0 0 0 1 0 0 0 0 0 0 0
   7       1 loop1 55 0 2140 24 0 0 0 0 0 14 24 0 0 0 0 0 0
   7       2 loop2 64 0 2182 15 0 0 0 0 0 8 15 0 0 0 0 0 0
   7       3 loop3 43 0 694 5 0 0 0 0 0 7 5 0 0 0 0 0 0
   7       4 loop4 48 0 718 5 0 0 0 0 0 9 5 0 0 0 0 0 0
   7       5 loop5 45 0 700 5 0 0 0 0 0 9 5 0 0 0 0 0 0
   7       6 loop6 50 0 722 5 0 0 0 0 0 4 5 0 0 0 0 0 0
   7       7 loop7 55 0 2168 11 0 0 0 0 0 7 11 0 0 0 0 0 0
 259       0 nvme0n1 69822 23136 5027652 9711 22327 24006 1777610 99291 0 42298 112201 0 0 0 0 2540 3197
 259       1 nvme0n1p1 619 1730 15002 227 2 0 2 1 0 17 229 0 0 0 0 0 0
 259       2 nvme0n1p2 68982 21406 5002938 9469 22325 24006 1777608 99290 0 43067 108760 0 0 0 0 0 0
 259       3 nvme0n1p3 49 0 1424 1 0 0 0 0 0 0 1 0 0 0 0 0 0
 259       4 nvme0n1p4 65 0 4432 4 0 0 0 0 0 5 4 0 0 0 0 0 0
   7       8 loop8 59 0 2192 12 0 0 0 0 0 10 12 0 0 0 0 0 0
   7       9 loop9 57 0 2150 17 0 0 0 0 0 12 17 0 0 0 0 0 0
   7      10 loop10 464 0 12120 42 0 0 0 0 0 38 42 0 0 0 0 0 0
   7      11 loop11 54 0 2150 18 0 0 0 0 0 12 18 0 0 0 0 0 0
   7      12 loop12 1764 0 184742 322 0 0 0 0 0 274 322 0 0 0 0 0 0
   7      13 loop13 43 0 696 9 0 0 0 0 0 10 9 0 0 0 0 0 0
   7      14 loop14 95 0 5146 20 0 0 0 0 0 18 20 0 0 0 0 0 0
   7      15 loop15 60 0 2204 25 0 0 0 0 0 18 25 0 0 0 0 0 0
   7      16 loop16 57 0 2132 21 0 0 0 0 0 13 21 0 0 0 0 0 0
   7      17 loop17 59 0 2188 16 0 0 0 0 0 11 16 0 0 0 0 0 0
   7      18 loop18 2271 0 79968 145 0 0 0 0 0 121 145 0 0 0 0 0 0
   7      19 loop19 3314 0 26752 72 0 0 0 0 0 71 72 0 0 0 0 0 0
   7      20 loop20 56 0 2128 19 0 0 0 0 0 11 19 0 0 0 0 0 0
   7      21 loop21 60 0 2172 20 0 0 0 0 0 9 20 0 0 0 0 0 0
   7      22 loop22 39 0 262 9 0 0 0 0 0 10 9 0 0 0 0 0 0
   7      23 loop23 45 0 298 9 0 0 0 0 0 9 9 0 0 0 0 0 0
   7      24 loop24 38 0 260 6 0 0 0 0 0 7 6 0 0 0 0 0 0
   7      25 loop25 43 0 286 8 0 0 0 0 0 9 8 0 0 0 0 0 0
   7      26 loop26 1056 0 91732 127 0 0 0 0 0 127 127 0 0 0 0 0 0
   7      27 loop27 60 0 2184 14 0 0 0 0 0 12 14 0 0 0 0 0 0
   7      28 loop28 43 0 696 7 0 0 0 0 0 8 7 0 0 0 0 0 0
   7      29 loop29 47 0 708 10 0 0 0 0 0 12 10 0 0 0 0 0 0
   7      30 loop30 45 0 700 9 0 0 0 0 0 11 9 0 0 0 0 0 0
   7      31 loop31 746 0 56030 118 0 0 0 0 0 135 118 0 0 0 0 0 0
   7      32 loop32 21 0 116 3 0 0 0 0 0 3 3 0 0 0 0 0 0
   7      33 loop33 36 0 670 2 0 0 0 0 0 2 2 0 0 0 0 0 0
   7      34 loop34 61 0 2186 16 0 0 0 0 0 9 16 0 0 0 0 0 0
   7      35 loop35 11 0 28 0 0 0 0 0 0 0 0 0 0 0 0 0 0



Columns:
1. Major number: identifies the devide driver type. 7 - loop device, 259 - nvme block device
2. Minor number: distinguishes between unique physical devices or partitions controlled by that driver
3. Device mame

--- Performance metrics (col 4 to 20): ---
Read stats:
4. Reads completed: Total number of successful read I/Os
5. Reads merged: I/O requests next to each other on the disk that the OS merged into a single request
6. Sectors read: Total disk sectors read. Sector = 512 bytes in linux
7. Time spent reading: Total milliseconds spent by all read operations

Write stats:
8. Writes completed: The total number of successful write I/Os
9. Writes merged: Adjacent write operations grouped together
10. Sectors written: Total disk sectors written
11. Time spent writing: Total milliseconds spent by all write operations

Active I/O & Time Keeping:
12. I/Os currently in progress. Requests issued to the device driver but not yet completed. (A 0 means the disk is currently idle)
13. Time spent doing I/Os (ms). The actual time the device had requests queued up
14. Weighted time spent doing I/Os (ms). This field increments at each I/O start/end by the number of in-flight I/Os multiplied by the time elapsed. It gives an idea of queue depth

Discard Statistics (Trim/SSD Optimization)
15. Discards completed
16. Discards merged
17. Sectors discarded
18. Time spent discarding (ms)

Flush Statistics (Cache clearing)
19. Flush requests completed
20. Time spent flushing (ms)

Important statistic:
Utilization / Time spent doing I/O (ms) (Field 13) If it increases by 1000ms after an interval of 1000ms, then the utulization was 100%.
Input/Output operations per second (IOPS): Field 4 + Field 8. Measures the frequency of total reads and writes hitting the disk
Throughput: Measures how much data per second is moving through the disk interface. Field 6(Sectors read) + Field 10(Sectors written). Throughput (bytes/sec) = d_sectors * 512 bytes
Average read latency: Avg = (Field 7: Time spent reading)/(Field 3: Reads completed)
Average write latency: Avg = (Field 11: Time spent writing)/(Field 8: Writes completed)
```