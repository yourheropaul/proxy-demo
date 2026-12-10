import { useEffect, useState } from "react";

type Payload = {
  error?: string;
  request_id?: string;
  op: string;
  args: any;
};

type callbackFn = (args: any) => undefined;

class API {
  socket: Websocket = undefined;
  subscribers = new Map<string, callbackFn>();

  constructor() {
    if (typeof window !== "undefined") {
      this.connect();
    }
  }

  connect() {
    this.socket = new WebSocket(
      location.origin.replace(/http/, "ws") + "/chat/api/ws"
    );

    this.socket.addEventListener("open", () => {
      console.log("WS connected");
    });

    this.socket.addEventListener("close", () => {
      setTimeout(() => {
        this.connect();
      }, 2000);
    });

    // Listen for messages
    this.socket.addEventListener("message", (event) => {
      const parsed: Payload = JSON.parse(event.data);
      if (parsed?.args?.error) {
        // If the token is expired, the server will issue a non-standard 419
        // response. In this case, the user will need to log in again. This
        // is not expected to happen under normal use; it's usually caused by
        // deleting the database in local development.
        if (parsed.args.http_status == 419) {
          localStorage.removeItem(localStorageName);
          window.location.href = import.meta.env.VITE_LOGIN_URL;
        }

        console.error("Error message from API: " + parsed.args.error);
      }

      this.publish(parsed.op, parsed.args);
    });
  }

  protected async waitForOpenSocket() {
    return new Promise((resolve) => {
      if (this.socket.readyState !== this.socket.OPEN) {
        this.socket.addEventListener("open", () => {
          resolve();
        });
      } else {
        resolve();
      }
    });
  }

  async sendPayload(payload: Payload) {
    await this.waitForOpenSocket();
    this.socket.send(JSON.stringify(payload));
  }

  send(op: string, args: any, request_id?: any) {
    this.sendPayload({ op, args, request_id });
  }

  subscribe(event: string, subscriber: callbackFn) {
    if (!this.subscribers.has(event)) {
      this.subscribers.set(event, []);
    }
    this.subscribers.get(event).push(subscriber);
  }

  unsubscribe(event, subscriber) {
    if (this.subscribers.has(event)) {
      const subscribers = this.subscribers
        .get(event)
        .filter((sub) => sub !== subscriber);
      this.subscribers.set(event, subscribers);
    }
  }

  publish(event, payload) {
    if (this.subscribers.has(event)) {
      this.subscribers.get(event).forEach((subscriber) => {
        subscriber(payload);
      });
    }
  }
}

const api = new API();

export const useApiState = <I, O>(
  op: string,
  args: I = {},
  deps: any[] = []
): [boolean, O] => {
  const [isLoading, setIsLoading] = useState(true);
  const [val, setVal] = useState<O>(null);

  const set = (payload) => {
    setVal(payload);
    setIsLoading(false);
  };

  useEffect(() => {
    api.subscribe(op, set);
    api.send(op, args);
    setIsLoading(true);
    return () => {
      api.unsubscribe(op, set);
    };
  }, deps); // eslint-disable-line

  return [isLoading, val];
};

export const syncApiState = <O>(op: string): [boolean, O] => {
  const [isLoading, setIsLoading] = useState(true);
  const [val, setVal] = useState<O>(null);

  const set = (payload) => {
    setVal(payload);
    setIsLoading(false);
  };

  useEffect(() => {
    api.subscribe(op, set);
    setIsLoading(true);
    return () => {
      api.unsubscribe(op, set);
    };
  }, []); // eslint-disable-line

  return [isLoading, val];
};

export const makeApiRequest = async <I, O>(op: string, args: I): Promise<O> => {
  return new Promise((resolve, reject) => {
    const resolver = (payload: any) => {
      api.unsubscribe(op, resolver);
      if (payload?.error) {
        return reject(payload.error);
      }
      return resolve(payload);
    };
    api.subscribe(op, resolver);
    api.send(op, args);
  });
};

// Types
export interface ChatPostMessage {
  from: string;
  message: string;
}

export interface ChatNotification {
  time: string;
  from: string;
  message: string;
}

export default api;
