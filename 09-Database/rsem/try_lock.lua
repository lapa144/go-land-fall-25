local set_key = KEYS[1]
local my_key = KEYS[2]

local limit = tonumber(ARGV[1])

local time = redis.call('TIME')
local my_score = time[1] + time[2] / 1000000

-- remove dead lock holders
local locks = redis.call('ZRANGE', set_key, '0', '-1')
for _, lock_key in ipairs(locks) do
    local exists = redis.call('EXISTS', lock_key)
    if exists == 0 then
        redis.call('ZREM', set_key, lock_key)
    end
end

redis.call('ZADD', set_key, 'NX', my_score, my_key)

local my_rank = redis.call('ZRANK', set_key, my_key)
if my_rank ~= nil and my_rank < limit then
    return 1
end
