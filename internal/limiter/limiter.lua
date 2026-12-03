local key = KEYS[1]
local bucket_size = tonumber(ARGV[1])
local refill_per_sec = tonumber(ARGV[2])
local now_ms = tonumber(ARGV[3])
local interval_sec = tonumber(ARGV[4])

local rcall = redis.call

local data = rcall("HMGET", key, "t", "u")

if data[1] == false then
    local tokens = bucket_size - 1
    rcall("HSET", key, "t", tokens, "u", now_ms)
    rcall("PEXPIRE", key, interval_sec * 1000 + 1000)
    return {1, tostring(tokens)}
end

local tokens_left = tonumber(data[1])
local last_updated = tonumber(data[2])

local elapsed_ms = now_ms - last_updated
local tokens_to_refill = elapsed_ms * refill_per_sec / 1000

tokens_left = math.min(bucket_size, tokens_left + tokens_to_refill)

if tokens_left >= 1 then
    tokens_left = tokens_left - 1
    rcall("HSET", key, "t", tokens_left, "u", now_ms)
    return {1, tostring(tokens_left)}
else
    return {0, tostring(tokens_left)}
end







