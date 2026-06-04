import { useState } from 'react';
import { Route, Routes } from 'react-router-dom';
import Header from './components/header/Header';
import Home from './components/home/Home';
import Login from './components/login/Login';
import Register from './components/register/Register';

function App ()
{
  const [ count, setCount ] = useState( 0 );

  return (
    <>
      <Header />
      <Routes>
        <Route path='/home' element={ <Home /> } ></Route>
        <Route path='/login' element={ <Login /> } ></Route>
        <Route path='/register' element={ <Register /> } ></Route>
      </Routes>
    </>
  );
}

export default App;
