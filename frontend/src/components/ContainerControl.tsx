import '../App.css';
import {ContainerSystemInfoProps} from '../types'
import {
    StartDB,
    StopDB,
    RestartDB,
    StartService,
    StopService,
    RestartService
} from "../../wailsjs/go/main/App";

import { useState } from "react";

function ContainerControl({ info }: ContainerSystemInfoProps) {
    const [error, setError] = useState<string | null>(null);
    const [loading, setLoading] = useState(false);

    const handle = async (action: () => Promise<any>) => {
        setLoading(true);
        try {
            await action();
        } catch (err: any) {
            console.log(err)
            setError(err || "Произошла ошибка");
        } finally {
            setLoading(false);
        }
    };

    return (
        <div className="info-b">
            <div className="info-b-header">Управление</div>
            {info ? (
                <div className="info-grid">
                    <p className="info-label">База данных:</p>
                    <div className="info-value">
                        <button
                            className="action-btn"
                            onClick={() => handle(info.isBDUp ? StopDB : StartDB)}
                            disabled={loading}
                        >
                            {info.isBDUp ? "Остановить" : "Запустить"}
                        </button>
                        {info.isBDUp && (
                            <button
                                className="action-btn secondary"
                                onClick={() => handle(RestartDB)}
                                disabled={loading}
                            >
                                Перезапустить
                            </button>
                        )}
                    </div>

                    <p className="info-label">Серверное приложение:</p>
                    <div className="info-value">
                        <button
                            className="action-btn"
                            onClick={() => handle(info.isBackUp ? StopService : StartService)}
                            disabled={loading}
                        >
                            {info.isBackUp ? "Остановить" : "Запустить"}
                        </button>
                        {info.isBackUp && (
                            <button
                                className="action-btn secondary"
                                onClick={() => handle(RestartService)}
                                disabled={loading}
                            >
                                Перезапустить
                            </button>
                        )}
                    </div>

                    <p className="info-label">Очистка диска:</p>
                    <div className="info-value">
                        <button
                            className="action-btn"
                            disabled={info.diskFreeGB >= 10 || loading}
                            title={info.diskFreeGB >= 10 ? "Недостаточно условий для очистки" : ""}
                            onClick={() => alert("Очистка диска пока не реализована")}
                        >
                            Запустить очистку
                        </button>
                    </div>
                </div>
            ) : (
                <p>Данных о системе не получено</p>
            )}

            {error && (
                <div className="modal-backdrop" onClick={() => setError(null)}>
                    <div className="modal" onClick={(e) => e.stopPropagation()}>
                        <h3>Ошибка</h3>
                        <p>{error}</p>
                        <button className="action-btn" onClick={() => setError(null)}>
                            Закрыть
                        </button>
                    </div>
                </div>
            )}
        </div>
    );
}

export default ContainerControl;