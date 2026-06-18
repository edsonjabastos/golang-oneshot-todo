"use client";

import { FormEvent, useEffect, useMemo, useState } from "react";
import { Check, Loader2, Pencil, Plus, RotateCcw, Trash2, X } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import { Input } from "@/components/ui/input";
import { createTodo, deleteTodo, listTodos, updateTodo } from "@/lib/api";
import type { Todo } from "@/lib/types";
import { cn } from "@/lib/utils";

type Filter = "all" | "active" | "done";

export function TodoApp() {
  const [todos, setTodos] = useState<Todo[]>([]);
  const [title, setTitle] = useState("");
  const [filter, setFilter] = useState<Filter>("all");
  const [editingID, setEditingID] = useState<number | null>(null);
  const [editingTitle, setEditingTitle] = useState("");
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [busyID, setBusyID] = useState<number | null>(null);
  const [error, setError] = useState<string | null>(null);

  async function refresh() {
    setLoading(true);
    setError(null);
    try {
      setTodos(await listTodos());
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => {
    void refresh();
  }, []);

  const stats = useMemo(() => {
    const done = todos.filter((todo) => todo.completed).length;
    return {
      total: todos.length,
      done,
      active: todos.length - done,
    };
  }, [todos]);

  const visibleTodos = useMemo(() => {
    if (filter === "active") {
      return todos.filter((todo) => !todo.completed);
    }
    if (filter === "done") {
      return todos.filter((todo) => todo.completed);
    }
    return todos;
  }, [filter, todos]);

  async function handleCreate(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const nextTitle = title.trim();
    if (!nextTitle) {
      return;
    }

    setSaving(true);
    setError(null);
    try {
      const created = await createTodo(nextTitle);
      setTodos((current) => [created, ...current]);
      setTitle("");
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setSaving(false);
    }
  }

  async function toggleTodo(todo: Todo) {
    setBusyID(todo.id);
    setError(null);
    try {
      const updated = await updateTodo(todo.id, { completed: !todo.completed });
      setTodos((current) => replaceTodo(current, updated));
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setBusyID(null);
    }
  }

  function beginEdit(todo: Todo) {
    setEditingID(todo.id);
    setEditingTitle(todo.title);
  }

  function cancelEdit() {
    setEditingID(null);
    setEditingTitle("");
  }

  async function saveEdit(todo: Todo) {
    const nextTitle = editingTitle.trim();
    if (!nextTitle) {
      return;
    }

    setBusyID(todo.id);
    setError(null);
    try {
      const updated = await updateTodo(todo.id, { title: nextTitle });
      setTodos((current) => replaceTodo(current, updated));
      cancelEdit();
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setBusyID(null);
    }
  }

  async function removeTodo(todo: Todo) {
    setBusyID(todo.id);
    setError(null);
    try {
      await deleteTodo(todo.id);
      setTodos((current) => current.filter((item) => item.id !== todo.id));
      if (editingID === todo.id) {
        cancelEdit();
      }
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setBusyID(null);
    }
  }

  return (
    <main className="min-h-screen bg-background">
      <section className="mx-auto flex min-h-screen w-full max-w-5xl flex-col gap-5 px-4 py-5 sm:px-6 lg:px-8">
        <header className="flex flex-col gap-4 border-b bg-background pb-5 sm:flex-row sm:items-end sm:justify-between">
          <div className="space-y-1">
            <p className="text-sm font-medium text-primary">SQLite local</p>
            <h1 className="text-3xl font-semibold text-foreground">Tarefas</h1>
          </div>
          <div className="grid grid-cols-3 gap-2 text-center text-sm sm:min-w-80">
            <Stat label="Total" value={stats.total} />
            <Stat label="Pendentes" value={stats.active} />
            <Stat label="Concluidas" value={stats.done} />
          </div>
        </header>

        <form className="flex flex-col gap-2 sm:flex-row" onSubmit={handleCreate}>
          <Input
            aria-label="Titulo da tarefa"
            disabled={saving}
            maxLength={160}
            onChange={(event) => setTitle(event.target.value)}
            placeholder="Adicionar tarefa"
            value={title}
          />
          <Button className="sm:w-36" disabled={saving || title.trim() === ""} type="submit">
            {saving ? <Loader2 className="h-4 w-4 animate-spin" /> : <Plus className="h-4 w-4" />}
            Adicionar
          </Button>
        </form>

        <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
          <div className="grid grid-cols-3 rounded-md border bg-card p-1 text-sm sm:w-80">
            <FilterButton active={filter === "all"} onClick={() => setFilter("all")}>Todas</FilterButton>
            <FilterButton active={filter === "active"} onClick={() => setFilter("active")}>Abertas</FilterButton>
            <FilterButton active={filter === "done"} onClick={() => setFilter("done")}>Feitas</FilterButton>
          </div>
          <Button disabled={loading} onClick={refresh} title="Recarregar" type="button" variant="outline">
            {loading ? <Loader2 className="h-4 w-4 animate-spin" /> : <RotateCcw className="h-4 w-4" />}
            Recarregar
          </Button>
        </div>

        {error ? (
          <div className="rounded-md border border-destructive/40 bg-destructive/10 px-4 py-3 text-sm text-destructive" role="alert">
            {error}
          </div>
        ) : null}

        <div className="overflow-hidden rounded-md border bg-card shadow-sm">
          {loading ? (
            <div className="flex min-h-52 items-center justify-center gap-2 text-sm text-muted-foreground">
              <Loader2 className="h-4 w-4 animate-spin" />
              Carregando
            </div>
          ) : visibleTodos.length === 0 ? (
            <div className="flex min-h-52 items-center justify-center px-4 text-center text-sm text-muted-foreground">
              Nenhuma tarefa nesta lista.
            </div>
          ) : (
            <ul className="divide-y">
              {visibleTodos.map((todo) => {
                const isEditing = editingID === todo.id;
                const isBusy = busyID === todo.id;

                return (
                  <li key={todo.id} className="flex flex-col gap-3 p-4 sm:flex-row sm:items-center">
                    <div className="flex min-w-0 flex-1 items-start gap-3">
                      <Checkbox
                        aria-label={todo.completed ? "Marcar como aberta" : "Marcar como concluida"}
                        checked={todo.completed}
                        className="mt-1"
                        disabled={isBusy}
                        onCheckedChange={() => void toggleTodo(todo)}
                      />

                      {isEditing ? (
                        <Input
                          aria-label="Editar titulo"
                          autoFocus
                          disabled={isBusy}
                          maxLength={160}
                          onChange={(event) => setEditingTitle(event.target.value)}
                          onKeyDown={(event) => {
                            if (event.key === "Enter") {
                              void saveEdit(todo);
                            }
                            if (event.key === "Escape") {
                              cancelEdit();
                            }
                          }}
                          value={editingTitle}
                        />
                      ) : (
                        <div className="min-w-0 flex-1">
                          <p className={cn("break-words text-sm font-medium", todo.completed && "text-muted-foreground line-through")}>
                            {todo.title}
                          </p>
                          <p className="mt-1 text-xs text-muted-foreground">Atualizada {formatDate(todo.updated_at)}</p>
                        </div>
                      )}
                    </div>

                    <div className="flex justify-end gap-2 sm:w-32">
                      {isEditing ? (
                        <>
                          <Button
                            aria-label="Salvar"
                            disabled={isBusy || editingTitle.trim() === ""}
                            onClick={() => void saveEdit(todo)}
                            size="icon"
                            title="Salvar"
                            type="button"
                          >
                            {isBusy ? <Loader2 className="h-4 w-4 animate-spin" /> : <Check className="h-4 w-4" />}
                          </Button>
                          <Button aria-label="Cancelar" onClick={cancelEdit} size="icon" title="Cancelar" type="button" variant="outline">
                            <X className="h-4 w-4" />
                          </Button>
                        </>
                      ) : (
                        <>
                          <Button
                            aria-label="Editar"
                            disabled={isBusy}
                            onClick={() => beginEdit(todo)}
                            size="icon"
                            title="Editar"
                            type="button"
                            variant="outline"
                          >
                            <Pencil className="h-4 w-4" />
                          </Button>
                          <Button
                            aria-label="Excluir"
                            disabled={isBusy}
                            onClick={() => void removeTodo(todo)}
                            size="icon"
                            title="Excluir"
                            type="button"
                            variant="destructive"
                          >
                            {isBusy ? <Loader2 className="h-4 w-4 animate-spin" /> : <Trash2 className="h-4 w-4" />}
                          </Button>
                        </>
                      )}
                    </div>
                  </li>
                );
              })}
            </ul>
          )}
        </div>
      </section>
    </main>
  );
}

function Stat({ label, value }: { label: string; value: number }) {
  return (
    <div className="rounded-md border bg-card px-3 py-2">
      <p className="text-lg font-semibold tabular-nums">{value}</p>
      <p className="text-xs text-muted-foreground">{label}</p>
    </div>
  );
}

function FilterButton({ active, children, onClick }: { active: boolean; children: React.ReactNode; onClick: () => void }) {
  return (
    <button
      className={cn(
        "h-9 rounded text-sm font-medium transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring",
        active ? "bg-primary text-primary-foreground" : "text-muted-foreground hover:bg-muted hover:text-foreground",
      )}
      onClick={onClick}
      type="button"
    >
      {children}
    </button>
  );
}

function replaceTodo(todos: Todo[], updated: Todo) {
  return todos.map((todo) => (todo.id === updated.id ? updated : todo));
}

function formatDate(value: string) {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) {
    return "agora";
  }
  return new Intl.DateTimeFormat("pt-BR", {
    dateStyle: "short",
    timeStyle: "short",
  }).format(date);
}

function errorMessage(error: unknown) {
  return error instanceof Error ? error.message : "Erro inesperado";
}