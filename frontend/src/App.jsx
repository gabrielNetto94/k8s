import { useState, useEffect } from 'react'

// URL da API — em produção, o Nginx proxy repassa para o backend.
// Em desenvolvimento, o Vite proxy cuida disso.
const API_URL = '/api/todos'

function App() {
  const [todos, setTodos] = useState([])
  const [newTitle, setNewTitle] = useState('')
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState(null)

  // Carrega as tarefas ao montar o componente
  useEffect(() => {
    fetchTodos()
  }, [])

  async function fetchTodos() {
    try {
      setLoading(true)
      const res = await fetch(API_URL)
      if (!res.ok) throw new Error('Erro ao buscar tarefas')
      const data = await res.json()
      setTodos(data || [])
      setError(null)
    } catch (err) {
      setError(err.message)
    } finally {
      setLoading(false)
    }
  }

  async function handleCreate(e) {
    e.preventDefault()
    if (!newTitle.trim()) return

    try {
      const res = await fetch(API_URL, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ title: newTitle.trim() }),
      })
      if (!res.ok) throw new Error('Erro ao criar tarefa')
      const todo = await res.json()
      setTodos([todo, ...todos])
      setNewTitle('')
      setError(null)
    } catch (err) {
      setError(err.message)
    }
  }

  async function handleToggle(todo) {
    try {
      const res = await fetch(`${API_URL}/${todo.id}`, {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ completed: !todo.completed }),
      })
      if (!res.ok) throw new Error('Erro ao atualizar tarefa')
      const updated = await res.json()
      setTodos(todos.map(t => (t.id === updated.id ? updated : t)))
      setError(null)
    } catch (err) {
      setError(err.message)
    }
  }

  async function handleDelete(id) {
    try {
      const res = await fetch(`${API_URL}/${id}`, { method: 'DELETE' })
      if (!res.ok) throw new Error('Erro ao deletar tarefa')
      setTodos(todos.filter(t => t.id !== id))
      setError(null)
    } catch (err) {
      setError(err.message)
    }
  }

  const completedCount = todos.filter(t => t.completed).length

  return (
    <div className="app">
      <header className="app-header">
        <h1>📋 Todo List</h1>
        <p>Aprendendo Kubernetes na prática</p>
      </header>

      {error && <div className="error">⚠️ {error}</div>}

      <form className="todo-form" onSubmit={handleCreate}>
        <input
          type="text"
          value={newTitle}
          onChange={e => setNewTitle(e.target.value)}
          placeholder="O que precisa ser feito?"
          autoFocus
        />
        <button type="submit">Adicionar</button>
      </form>

      {loading ? (
        <div className="loading">Carregando...</div>
      ) : todos.length === 0 ? (
        <div className="empty-state">
          <div className="emoji">🎉</div>
          <p>Nenhuma tarefa ainda. Adicione uma acima!</p>
        </div>
      ) : (
        <>
          <div className="todo-list">
            {todos.map(todo => (
              <div key={todo.id} className="todo-item">
                <div
                  className={`todo-checkbox ${todo.completed ? 'checked' : ''}`}
                  onClick={() => handleToggle(todo)}
                />
                <span className={`todo-text ${todo.completed ? 'completed' : ''}`}>
                  {todo.title}
                </span>
                <button
                  className="todo-delete"
                  onClick={() => handleDelete(todo.id)}
                  title="Remover tarefa"
                >
                  ✕
                </button>
              </div>
            ))}
          </div>
          <div className="todo-stats">
            <span>📊 {todos.length} {todos.length === 1 ? 'tarefa' : 'tarefas'}</span>
            <span>✅ {completedCount} {completedCount === 1 ? 'concluída' : 'concluídas'}</span>
          </div>
        </>
      )}
    </div>
  )
}

export default App
