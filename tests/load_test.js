import grpc from 'k6/net/grpc';
import { check } from 'k6';

const client = new grpc.Client();
client.load(['proto'], 'ratelimiter.proto');

const routes = ['login', 'signup', 'post'];

const DISTINCT_CLIENTS = 5000;

const clientIps = [];
for (let i = 0; i < DISTINCT_CLIENTS; i++) {
  const a = Math.floor(i / 65536);
  const b = Math.floor((i % 65536) / 256);
  const c = i % 256;
  clientIps.push(`10.${a}.${b}.${c}`);
}

export const options = {
  vus: 25,
  duration: '30s',
};

export default function () {
  if (__ITER === 0) {
    client.connect('rate_limiter:6000', { plaintext: true });
  }

  const resourceName = routes[__ITER % routes.length];

  const idx = ( (__VU * 7919 + __ITER * 131) % DISTINCT_CLIENTS + DISTINCT_CLIENTS ) % DISTINCT_CLIENTS;
  const clientIp = clientIps[idx];

  const res = client.invoke(
    'rate_limiter.RateLimiter/Check',
    {
      clientIp: clientIp, // <-- Different per pick, this is your user identity
      resourceName: resourceName,
    },
    {
      metadata: {
        // SAME token for all - OK if key is based on clientIp
        token: "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJvd25lck5hbWUiOiJ0ZXN0LTEiLCJpc3MiOiJyYXRlX2xpbWl0ZXIiLCJleHAiOjQ5NDk3MTM4NzN9.YIk3-5IS76qdwru43lrVCjGWj9oeQpAtsYUIZnDSYlQ",
        req_id: `${__VU}-${__ITER}`,
      },
    },
  );

  check(res, {
    [`${resourceName}: RPC completed`]: (r) => r && r.status === grpc.StatusOK,
  });
}

