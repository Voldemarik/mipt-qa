import http from 'k6/http';
import { check } from 'k6';
import exec from 'k6/execution';

const BASE_URL = 'http://127.0.0.1:3333';
const RATES = [250, 350, 400, 450, 500];

function stages(share) {
    return RATES.flatMap((rate, index) => {
        const target = rate * share / 2;

        return [
            {
                duration: index === 0 ? '0s' : '1s',
                target,
            },
            {
                duration: index === 0 ? '30s' : '29s',
                target,
            },
        ];
    });
}

export const options = {
    scenarios: {
        read: {
            executor: 'ramping-arrival-rate',
            exec: 'read',
            startRate: 20,
            timeUnit: '1s',
            preAllocatedVUs: 100,
            maxVUs: 500,
            stages: stages(0.8),
        },
        write: {
            executor: 'ramping-arrival-rate',
            exec: 'write',
            startRate: 5,
            timeUnit: '1s',
            preAllocatedVUs: 50,
            maxVUs: 200,
            stages: stages(0.2),
        },
    },

    thresholds: {
        http_req_duration: ['p(95)<150', 'p(99)<300'],
        http_req_failed: ['rate<0.01'],
        checks: ['rate>0.99'],
    },

    summaryTrendStats: [
        'avg', 'min', 'med', 'max', 'p(95)', 'p(99)',
    ],
};

function randomInt(min, max) {
    return Math.floor(Math.random() * (max - min + 1)) + min;
}

function json(response) {
    try {
        return response.json();
    } catch (_) {
        return null;
    }
}

function params(name, token = null) {
    const headers = {
        'Content-Type': 'application/json',
    };

    if (token) {
        headers.Authorization = `Token ${token}`;
    }

    return {
        headers,
        tags: { name },
    };
}

export function setup() {
    const credentials = JSON.stringify({
        username: `qa_${Date.now()}`,
        password: 'Test12345',
    });

    const registration = http.post(
        `${BASE_URL}/api/users`,
        credentials,
        params('POST /api/users')
    );

    const registered = check(registration, {
        'registration: status 201': (r) => r.status === 201,
        'registration: valid body': (r) =>
            Number.isInteger(json(r)?.id) &&
            typeof json(r)?.username === 'string',
    });

    if (!registered) {
        exec.test.abort('Registration failed');
    }

    const login = http.post(
        `${BASE_URL}/api/users/token/login`,
        credentials,
        params('POST /api/users/token/login')
    );

    const authorized = check(login, {
        'login: status 200': (r) => r.status === 200,
        'login: valid token': (r) =>
            typeof json(r)?.token === 'string' &&
            json(r).token.length > 0,
    });

    if (!authorized) {
        exec.test.abort('Authorization failed');
    }

    return { token: json(login).token };
}

export function read(data) {
    const quotes = http.get(
        `${BASE_URL}/api/quotes`,
        params('GET /api/quotes')
    );

    check(quotes, {
        'quotes: status 200': (r) => r.status === 200,
        'quotes: valid body': (r) =>
            Array.isArray(json(r)?.quotes) &&
            json(r).quotes.length > 0,
    });

    const ratings = http.get(
        `${BASE_URL}/api/ratings`,
        params('GET /api/ratings', data.token)
    );

    check(ratings, {
        'ratings: status 200': (r) => r.status === 200,
        'ratings: valid body': (r) =>
            Array.isArray(json(r)?.ratings),
    });
}

export function write(data) {
    const pizzaData = JSON.stringify({
        maxCaloriesPerSlice: randomInt(400, 1200),
        mustBeVegetarian: Math.random() < 0.5,
        minNumberOfToppings: 2,
        maxNumberOfToppings: randomInt(2, 6),
    });

    const pizza = http.post(
        `${BASE_URL}/api/pizza`,
        pizzaData,
        params('POST /api/pizza', data.token)
    );

    const generated = check(pizza, {
        'pizza: status 200': (r) => r.status === 200,
        'pizza: valid body': (r) =>
            Number.isInteger(json(r)?.pizza?.id) &&
            typeof json(r)?.pizza?.name === 'string' &&
            Array.isArray(json(r)?.pizza?.ingredients),
    });

    if (!generated) {
        return;
    }

    const pizzaId = json(pizza).pizza.id;
    const stars = randomInt(1, 5);

    const rating = http.post(
        `${BASE_URL}/api/ratings`,
        JSON.stringify({
            pizza_id: pizzaId,
            stars,
        }),
        params('POST /api/ratings', data.token)
    );

    check(rating, {
        'rating: status 201': (r) => r.status === 201,
        'rating: valid body': (r) =>
            Number.isInteger(json(r)?.id) &&
            json(r)?.pizza_id === pizzaId &&
            json(r)?.stars === stars,
    });
}