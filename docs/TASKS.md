# Local task runtime preview

Initialize an identity first (agentcell init --name cell, or normal start).

    agentcell tasks submit --skill text.upper --id 0123456789abcdef0123456789abcdef "hello"
    agentcell tasks run --id 0123456789abcdef0123456789abcdef
    agentcell tasks get --id 0123456789abcdef0123456789abcdef
    agentcell tasks list
    agentcell tasks cancel --id OTHER_TASK_ID

All commands accept --data DIR. Submit alone never executes. If omitted, ID is randomly generated. Same ID, skill, text and timeout return the existing task; different payload is rejected. Run claims a submitted task exactly once among cooperating local CLI processes; it is synchronous and only executes a compiled pure native skill. Cancel can claim a pending task; it cannot cancel an already claimed task from another process. Ctrl+C cancels the local execution context; timeouts are cooperative (1ms–30s, default 5s).

Records are immutable JSON files under DIR/tasks/ID, installed with exclusive hard links from synced temporary files. Requires a local filesystem with hard-link support (e.g. NTFS/APFS/ext4); no unsafe fallback. This is process-crash-oriented persistence, not a power-loss durability guarantee: directory metadata is not fsynced. A crash after claim but before result leaves running_or_interrupted and is never automatically retried. The status deliberately does not claim that a process is still alive. No automatic task recovery, background workers, cross-process running cancellation, remote A2A Task endpoints or model execution yet.

Tasks contain input/output in plaintext. Keep data directory private; use Windows ACLs, do not store secrets. Current configured API key is blocked in submit, but other sensitive data is not automatically detected. Local OS users with write access are trusted administrators. List returns up to 100 tasks ordered by lexical ID; use --after LAST_ID; scan limited to 10,000 directory entries. No automatic retention or deletion yet.
