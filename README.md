# malenkyi

маленький (malénʹkyj) *adj.* little, small, or tiny, often carrying an affectionate or tender nuance.

## Description
Snowflake ID generator. Supports up to 1024 machines generating 4096 IDs every millisecond for ~69.7 years.

## How to use
```go
g, _ := malenkyi.NewGenerator(epoch, machineID)

id := g.NextID() // 4506041370070220800
g.Time(id)       // 2025-09-07 21:19:40.825 -0700 PDT
g.MachineID(id)  // 0
g.Sequence(id)   // 0

id = g.NextID()  // 4506041370070220801
g.Time(id)       // 2025-09-07 21:19:40.825 -0700 PDT
g.MachineID(id)  // 0
g.Sequence(id)   // 1
```
