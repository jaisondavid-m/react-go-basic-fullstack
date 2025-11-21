import React, { useEffect, useState } from 'react'
import axios from "axios"

function App() {

  const [books,setBooks]=useState([]);
  const [newtitle,setNewtitle]=useState("");
  const [error,setError]=useState("");

  const getBook = async ()=>{
    try {
      const res = await axios.get("http://localhost:8000/books")
      setBooks(res.data);
      setError("")
    } catch (err) {
        setError(err);
    }
  }
  useEffect(()=>{
    getBook();
  },[])

  const addBooks = async (e)=>{
    e.preventDefault();
    try {
      await axios.post("http://localhost:8000/addbooks",{title:newtitle});
      setNewtitle("");
      setError("")
      getBook();
    } catch (err) {
      setError(err)
    }
  }

  return (
    <div>
      <ul>
        {
          books.map((b,i)=>(
            <li key={i}>{b.title}</li>
          ))
        }
      </ul>
      <h3>add a new book</h3>
      <form onSubmit={addBooks}>
        <input type="text" value={newtitle} onChange={(e)=>setNewtitle(e.target.value)} placeholder='Enter the Book Name'/>
        <button type='submit'>add Book</button>
      </form>
      {error && <p style={{color: "red"}}>{error}</p>}
    </div>
  )
}

export default App
