import { del, get, patch, post } from "@/api/http";

export interface Todo {
  id: number;
  title: string;
  done: boolean;
  created_at: string;
}

export interface ListTodosQuery {
  keyword?: string;
  done?: string;
}

export function listTodos(query: ListTodosQuery = {}): Promise<Todo[]> {
  const params: Record<string, string> = {};
  if (query.keyword) {
    params.keyword = query.keyword;
  }
  if (query.done) {
    params.done = query.done;
  }
  return get<Todo[]>("/api/v1/todos", params).then((rows) => rows || []);
}

export function createTodo(title: string): Promise<Todo> {
  return post<Todo>("/api/v1/todos", { title });
}

export function updateTodo(id: number, body: { title?: string; done?: boolean }): Promise<Todo> {
  return patch<Todo>("/api/v1/todos/" + id, body);
}

export function deleteTodo(id: number): Promise<void> {
  return del<void>("/api/v1/todos/" + id);
}
