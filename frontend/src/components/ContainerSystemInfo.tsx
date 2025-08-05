import '../App.css';
import { ContainerSystemInfoProps } from '../types'

function ContainerSystemInfo({ info }: ContainerSystemInfoProps) {
    return (
        <div className="info-b">
            <div className="info-b-header">Информация о системе</div>
            {info ? (
                <div className="info-grid">
                    <p className="info-label">ОС:</p>
                    <p className="info-value">{info.os}</p>

                    <p className="info-label">CPU:</p>
                    <p className="info-value">{info.cpuUsage.toFixed(2)}%</p>

                    <p className="info-label">RAM:</p>
                    <p className="info-value">{info.memoryUsage.toFixed(2)}%</p>

                    <p className="info-label">Свободно на диске C:</p>
                    <p className="info-value">{info.diskFreeGB.toFixed(2)} ГБ</p>

                    <p className="info-label">WSL:</p>
                    <p
                        className={`info-value ${!info.wslInstalled ? "not-installed" : ""
                            }`}
                    >
                        {info.wslInstalled ? info.wslIp : "Не установлен"}
                    </p>

                    <p className="info-label">WSL Docker:</p>
                    <p
                        className={`info-value ${!(info.wslInstalled && info.dockerExist) ? "not-installed" : ""
                            }`}
                    >
                        {info.wslInstalled && info.dockerExist ? "Установлен" : "Не установлен"}
                    </p>
                </div>
            ) : (
                <p>Данных о системе не получено, обратитесь к администратору</p>
            )}
        </div>
    );
};

export default ContainerSystemInfo;