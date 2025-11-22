import http from 'k6/http';
import { check, sleep } from 'k6';
import { uuidv4 } from 'https://jslib.k6.io/k6-utils/1.1.0/index.js';

export let options = {
  stages: [
    { duration: '10s', target: 10 },
    { duration: '30s', target: 50 },
    { duration: '10s', target: 0 },
  ],
};

const AUTHOR_ID = 'd858fcb4-6146-4e31-876b-8ec21a7f1432';

export default function () {
  const payload = JSON.stringify({
    title: `Load Test PR ${uuidv4()}`,
    author_id: AUTHOR_ID,
  });

  const params = {
    headers: {
      'Content-Type': 'application/json',
    },
  };

  let res = http.post('http://localhost:8080/api/v1/pull-requests', payload, params);

  check(res, {
    'is status 201': (r) => r.status === 201,
  });

  sleep(1);
}