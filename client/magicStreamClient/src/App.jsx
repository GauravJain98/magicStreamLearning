import { Route, Routes } from 'react-router-dom';
import Header from './components/header/Header';
import Home from './components/home/Home';
import Layout from './components/Layout';
import Login from './components/login/Login';
import Register from './components/register/Register';
import RequiredAuth from './components/RequiredAuth';

function App ()
{
  return (
    <>
      <Header />
      <Routes path="/" element={ <Layout /> }>
        <Route path="/" element={ <Home /> } ></Route>
        <Route path="/login" element={ <Login /> } ></Route>
        <Route path="/register" element={ <Register /> } ></Route>
        <Route element={ <RequiredAuth /> } >
          {/* <Route path="recommended" element={ <Recommended /> } /> */ }
        </Route>
      </Routes>
    </>
  );
}

export default App;
