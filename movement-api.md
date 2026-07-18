# Movement Control API for LLM Clients

Use this document as the complete contract for an LLM or LLM-controlled agent
that needs to operate the `r2d2-server` movement API.

## LLM Integration Contract

- Movement commands are sent only through `WS /ws/movement`.
- Do not invent an HTTP movement endpoint. There is no `POST /movement`.
- Send exactly one JSON object per movement command.
- The only valid command field is `direction`.
- The only valid directions are `forward`, `backward`, `left`, `right`,
  `rotate_cw`, `rotate_ccw`, and `stop`.
- Always send `stop` when movement should end, when control is released, or
  before intentionally closing the socket.
- Treat any response with `status: "inactive"` or `status: "error"` as not
  moving the robot.
- Check `motor.available` and `motor_error` before claiming the robot moved.
- If the WebSocket disconnects unexpectedly, reconnect before sending more
  commands.

## Minimal Command Flow

1. Open `ws://<host>:<port>/ws/movement`.
2. Read the initial connection message.
3. Send `{"direction":"forward"}` or another supported direction.
4. Read the response.
5. Send `{"direction":"stop"}` to stop motion.

Minimal example:

```json
{"direction":"forward"}
```

Stop example:

```json
{"direction":"stop"}
```

## Data Contract

Use these TypeScript-style definitions as the source of truth.

```ts
type Direction =
  | "forward"
  | "backward"
  | "left"
  | "right"
  | "rotate_cw"
  | "rotate_ccw"
  | "stop";

type MovementRequest = {
  direction: Direction;
};

type MotorStatus = {
  available: boolean;
  mode: "gpio" | "noop";
  error: string | null;
  pins: {
    IN1: 17;
    IN2: 27;
    IN3: 22;
    IN4: 23;
  };
};

type ConnectedMessage = {
  type: "connected";
  direction: "stop";
  motor: MotorStatus;
};

type MovementAcceptedResponse = {
  direction: Direction;
  status: "accepted";
  timestamp: string;
  motor_available: true;
  motor_error: null;
  motor: MotorStatus;
};

type MovementInactiveResponse = {
  direction: Direction;
  status: "inactive";
  timestamp: string;
  motor_available: false;
  motor_error: string | null;
  motor: MotorStatus;
};

type MovementErrorResponse = {
  status: "error";
  message: "Payload must be an object" | "Unsupported movement direction";
  motor: MotorStatus;
};

type MovementResponse =
  | ConnectedMessage
  | MovementAcceptedResponse
  | MovementInactiveResponse
  | MovementErrorResponse;
```

## Base URL

Use the host and port where the FastAPI app is running.

```text
http://127.0.0.1:8000
```

For WebSocket connections, convert the HTTP scheme:

| Page/API scheme | WebSocket scheme |
| --- | --- |
| `http://` | `ws://` |
| `https://` | `wss://` |

Example local movement socket:

```text
ws://127.0.0.1:8000/ws/movement
```

## Endpoints

| Endpoint | Protocol | Purpose |
| --- | --- | --- |
| `/ws/movement` | WebSocket | Send movement commands and receive command results. |
| `/motor/status` | HTTP `GET` | Read motor driver availability, mode, errors, and GPIO pin mapping. |

There is no HTTP `POST` endpoint for movement commands.

## Movement WebSocket Details

Connect to:

```text
WS /ws/movement
```

When the socket connects, the server immediately sends a connection message:

```json
{
  "type": "connected",
  "direction": "stop",
  "motor": {
    "available": true,
    "mode": "gpio",
    "error": null,
    "pins": {
      "IN1": 17,
      "IN2": 27,
      "IN3": 22,
      "IN4": 23
    }
  }
}
```

### Command Request Schema

Send a JSON object with a `direction` field:

```json
{
  "direction": "forward"
}
```

Supported directions and behavior:

| Direction | Behavior |
| --- | --- |
| `forward` | Drive forward. |
| `backward` | Drive backward. |
| `left` | Turn left. |
| `right` | Turn right. |
| `rotate_cw` | Rotate clockwise. Internally uses the same pin state as `right`. |
| `rotate_ccw` | Rotate counterclockwise. Internally uses the same pin state as `left`. |
| `stop` | Turn all motor outputs off. |

### Successful Response

When the command is accepted and GPIO is available, the response has
`status: "accepted"`:

```json
{
  "direction": "forward",
  "status": "accepted",
  "timestamp": "2026-07-15T10:30:45.123456+00:00",
  "motor_available": true,
  "motor_error": null,
  "motor": {
    "available": true,
    "mode": "gpio",
    "error": null,
    "pins": {
      "IN1": 17,
      "IN2": 27,
      "IN3": 22,
      "IN4": 23
    }
  }
}
```

### Inactive Motor Response

If GPIO is unavailable, the server stays online and accepts the WebSocket
message, but reports the command as inactive:

```json
{
  "direction": "forward",
  "status": "inactive",
  "timestamp": "2026-07-15T10:30:45.123456+00:00",
  "motor_available": false,
  "motor_error": "Unable to load any default pin factory!",
  "motor": {
    "available": false,
    "mode": "noop",
    "error": "Unable to load any default pin factory!",
    "pins": {
      "IN1": 17,
      "IN2": 27,
      "IN3": 22,
      "IN4": 23
    }
  }
}
```

### Invalid Request Response

If the payload is not a JSON object:

```json
{
  "status": "error",
  "message": "Payload must be an object",
  "motor": {
    "available": true,
    "mode": "gpio",
    "error": null,
    "pins": {
      "IN1": 17,
      "IN2": 27,
      "IN3": 22,
      "IN4": 23
    }
  }
}
```

If `direction` is missing or unsupported:

```json
{
  "status": "error",
  "message": "Unsupported movement direction",
  "motor": {
    "available": true,
    "mode": "gpio",
    "error": null,
    "pins": {
      "IN1": 17,
      "IN2": 27,
      "IN3": 22,
      "IN4": 23
    }
  }
}
```

## Motor Status

Read current motor status with:

```text
GET /motor/status
```

Example response:

```json
{
  "available": false,
  "mode": "noop",
  "error": "Unable to load any default pin factory!",
  "pins": {
    "IN1": 17,
    "IN2": 27,
    "IN3": 22,
    "IN4": 23
  }
}
```

Fields:

| Field | Type | Description |
| --- | --- | --- |
| `available` | boolean | `true` when the GPIO motor backend is available. |
| `mode` | string | `gpio` when using real GPIO, `noop` when running without GPIO. |
| `error` | string or null | Last motor initialization or command error. |
| `pins` | object | GPIO pin mapping for the motor driver inputs. |

## Client Examples

### Browser JavaScript

```js
const socket = new WebSocket("ws://127.0.0.1:8000/ws/movement");

socket.addEventListener("message", (event) => {
  console.log(JSON.parse(event.data));
});

socket.addEventListener("open", () => {
  socket.send(JSON.stringify({ direction: "forward" }));
  setTimeout(() => {
    socket.send(JSON.stringify({ direction: "stop" }));
  }, 500);
});
```

### `wscat`

```bash
wscat -c ws://127.0.0.1:8000/ws/movement
```

Then send:

```json
{"direction":"forward"}
```

Stop the robot:

```json
{"direction":"stop"}
```

## Required Client Behavior

- Send `stop` when the user releases all movement controls.
- Send `stop` before closing the socket when possible.
- Treat `inactive` as a non-driving state and show the motor error to the user.
- Reconnect if the socket closes unexpectedly.
- Do not send multiple directions in one message; each message represents one
  movement command.
- Do not send free-form natural language over the socket.
- Do not send speed, duration, angle, distance, or multiple-axis fields. The
  current API does not support those fields.

## GPIO Pin States

The current motor controller maps directions to GPIO output states as follows:

| Direction | IN1 | IN2 | IN3 | IN4 |
| --- | --- | --- | --- | --- |
| `forward` | on | off | on | off |
| `backward` | off | on | off | on |
| `left` | off | on | on | off |
| `right` | on | off | off | on |
| `rotate_cw` | on | off | off | on |
| `rotate_ccw` | off | on | on | off |
| `stop` | off | off | off | off |

## Disconnect Behavior

When a movement WebSocket disconnects, the server calls `stop()` on the robot
controller. This turns all motor outputs off when the motor backend is
available.
