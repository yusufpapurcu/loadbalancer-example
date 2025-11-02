import http from 'k6/http';
import { check, sleep } from 'k6';

export const options = {
  scenarios: {
    shared_iter_scenario: {
      executor: 'constant-vus',
      vus: 50,
      duration: '30s',
    }
  }
};

export default function () {
  const res = http.get('http://localhost:8080/');

  check(res, {
    'status is 200': (r) => r.status === 200,
    'response time < 500ms': (r) => r.timings.duration < 500,
  });
}
