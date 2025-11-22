import http from 'k6/http';
import { check, sleep } from 'k6';
import { uuidv4, randomItem } from 'https://jslib.k6.io/k6-utils/1.1.0/index.js';

export const options = {
  stages: [
    { duration: '5s', target: 10 },
    { duration: '10s', target: 20 },
    { duration: '5s', target: 0 },
  ],
  thresholds: {
    http_req_duration: ['p(99)<300'],
  },
};

const BASE_URL = 'http://localhost:8080';

export function setup() {
  const users = [];
  for (let i = 0; i < 20; i++) {
    users.push({
      user_id: uuidv4(),
      username: `load_user_${i}`,
      is_active: true,
    });
  }

  const teamPayload = JSON.stringify({
    team_name: `LoadTest Team ${uuidv4()}`,
    members: users,
  });

  const params = { headers: { 'Content-Type': 'application/json' } };

  const res = http.post(`${BASE_URL}/team/add`, teamPayload, params);

  check(res, {
    'Setup: Team created': (r) => r.status === 201,
  });

  if (res.status !== 201) {
    console.error('Setup failed: ' + res.body);
  }

  return { userIds: users.map(u => u.user_id) };
}

export default function (data) {
  const randomAuthorID = randomItem(data.userIds);

  const prID = uuidv4();

  const payload = JSON.stringify({
    pull_request_id: prID,
    pull_request_name: `Load Test PR ${prID.substring(0, 8)}`,
    author_id: randomAuthorID,
  });

  const params = {
    headers: {
      'Content-Type': 'application/json',
    },
  };

  const res = http.post(`${BASE_URL}/pullRequest/create`, payload, params);

  check(res, {
    'is status 201': (r) => r.status === 201,
    'has assigned reviewers': (r) => r.json('pr.assigned_reviewers') !== undefined,
  });

  sleep(1);
}