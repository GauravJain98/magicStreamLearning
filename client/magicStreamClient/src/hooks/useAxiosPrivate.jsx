import axios from 'axios';
import useAuth from './useAuth';
const apiURL = import.meta.env.VITE_API_BASE_URL;

const useAxiosPrivate = () =>
{
  const axiosAuth = axios.create( {
    baseURL: apiURL,
  } );

  const { auth, setAuth } = useAuth();

  axiosAuth.interceptors.request.use( ( config ) =>
  {
    if ( auth?.token )
    {
      config.headers.Authorization = `Bearer ${ auth.token }`;
    }
    return config;
  } );

  return axiosAuth;
};

export default useAxiosPrivate;