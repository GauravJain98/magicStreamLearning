import { Route, Routes } from 'react-router-dom';
import Header from './components/header/Header';
import Home from './components/home/Home';
import Layout from './components/Layout';
import Login from './components/login/Login';
import Recommended from './components/recommended/Recommended';
import Register from './components/register/Register';
import RequiredAuth from './components/RequiredAuth';
import Review from './components/review/Review';

const updatMovieReview = ( imdb_id ) =>
{
  navigate( `/review/${ imdb_id }` );
};

function App ()
{
  return (
    <>
      <Header />
      <Routes path="/" element={ <Layout /> }>
        <Route path="/" element={ <Home updatMovieReview={ updatMovieReview } /> } ></Route>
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
