import { useEffect, useState } from "react"
import axios from "axios";


const App = () => {

  const [todos , setTodos] = useState([]);
  const [task , setTask] = useState("");


  useEffect(() => {
    axios.get("http://localhost:8080/todos")
    .then(res => setTodos(res.data))
    .catch(err => console.error(err));
  },[]);


  const addTodo = async () => {
    if(!task) return;
    try {
      const res = await axios.post("http://localhost:8080/todo", {title : task});
      setTodos([...todos , res.data]);
      setTask("");

    } catch (err){
      console.error(err);
    }
  }



  return (
    <>
      <div style={{ padding: "1rem" }}>
        <h1>✅ Todo App with Core Go (Mutex)</h1>
        <input
          type="text"
          value={task}
          onChange={(e) => setTask(e.target.value)}
          placeholder="New task..."
        />
        <button onClick={addTodo}>Add</button>
        <ul>
          {todos.map((todo) => (
            <li key={todo.id}>
              {todo.title} {todo.done ? "✔️" : ""}
            </li>
          ))}
        </ul>
      </div>
    </>
  );
}

export default App