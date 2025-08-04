import '../App.css';
import {ContainerSystemInfoProps} from '../types'

function ContainerServiceInfo({ info }: ContainerSystemInfoProps) {
    const renderStatus = (isUp: boolean) => (
        <span className={`status-badge ${isUp ? "up" : "down"}`}>
            {isUp ? "Запущено" : "Лежит"}
        </span>
    );

    return (
        <div className="info-b">
            <div className="info-b-header">Информация о сервисах</div>
            {info ? (
                <div className="info-grid">
                    <p className="info-label">База данных:</p>
                    <p className="info-value">{renderStatus(info.isBDUp)}</p>

                    <p className="info-label">Серверное приложение:</p>
                    <p className="info-value">{renderStatus(info.isBackUp)}</p>
                </div>
            ) : (
                <p>Данных о сервисах не получено</p>
            )}
        </div>
    );
}


export default ContainerServiceInfo;