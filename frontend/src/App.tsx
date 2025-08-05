import { useEffect, useState } from 'react';
import './App.css';
import { GetInfo, InstallDocker } from '../wailsjs/go/main/App';
import { SystemInfo } from './types'
import ContainerSystemInfo from './components/ContainerSystemInfo';
import ContainerServiceInfo from './components/ContainerServiceInfo';
import ContainerControl from './components/ContainerControl';
import ContainerLog from './components/ContainerLog';
import ContainerServiceUpdate from './components/ContainerServiceUpdate';
import ContainerInfo from './components/ContainerInfo';

function App() {
    const [info, setInfo] = useState<SystemInfo | null>(null);

    const fetchInfo = async () => {
        const res = await GetInfo();
        setInfo(res);
    };

    const handleInstallDocker = async () => {
        const confirmed = window.confirm("Установить Docker?");
        if (confirmed) {
            await InstallDocker();
            alert("Docker установлен.");
        }
    };

    useEffect(() => {
        fetchInfo();
        const interval = setInterval(() => {
            fetchInfo();
        }, 3000);

        return () => clearInterval(interval);
    }, []);

    return (
        <div className='main-container'>
            <div className="container">
                {info ? (
                    <>
                        <ContainerSystemInfo info={info} />
                        <ContainerServiceInfo info={info} />
                        <ContainerControl info={info} />
                    </>) : (
                    <p>Загрузка...</p>
                )}
            </div>
            <div className="container">
                {
                    info ? (
                        <>
                            <ContainerLog />
                            <ContainerServiceUpdate info={info} />
                        </>
                    ): (<></>)
                }
            </div>
            <div className="container">
                {
                    info ? (
                        <>
                            <ContainerInfo info={info} />
                        </>
                    ): (<></>)
                }
            </div>
        </div>
    );
}

export default App;
