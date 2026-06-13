import { Route, Routes, useNavigate } from 'react-router-dom';
import Header from './components/header/Header';
import Home from './components/home/Home';
import Layout from './components/Layout';
import Login from './components/login/Login';
import Recommended from './components/recommended/Recommended';
import Register from './components/register/Register';
import RequiredAuth from './components/RequiredAuth';
import Review from './components/review/Review';



function App ()
{
  const navigate = useNavigate();

  const updateMovieReview = ( imdb_id ) =>
  {
    navigate( `/review/${ imdb_id }` );
  };
  return (
    <>
      <Header />
      <Routes path="/" element={ <Layout /> }>
        <Route path="/" element={ <Home updateMovieReview={ updateMovieReview } /> } ></Route>
        <Route path="/login" element={ <Login /> } ></Route>
        <Route path="/register" element={ <Register /> } ></Route>
        <Route element={ <RequiredAuth /> } >
          <Route path="/recommended" element={ <Recommended /> } />
          <Route path="/review/:imdb_id" element={ <Review /> } />
        </Route>
      </Routes>
    </>
  );
}

export default App;
