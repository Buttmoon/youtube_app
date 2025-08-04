import { useState } from 'react';
import { UpdateService, SaveEnv, GetEnvContent, InstallService, MigrateData, SetupPowershell } from '../../wailsjs/go/main/App';
import '../App.css';

function ContainerServiceUpdate() {
    const [envContent, setEnvContent] = useState<string | null>(null);
    const [envEditing, setEnvEditing] = useState("");

    const handleSetupPowershellClick = async () => {
        try{
            await SetupPowershell()
            alert("Powershell успешно настроен")
        }catch(err: any){
            const msg = err || err.toString();
            alert("Ошибка: " + msg);
        }
    }
    const handleMigrateClick = async () => {
        try{
            await MigrateData()
            alert("Миграция успешно прошла")
        }catch(err: any){
            const msg = err || err.toString();
            alert("Ошибка: " + msg);
        }
    }

    const handleInstallServiceClick = async () => {
        try {
            await InstallService()
            alert("Установленно успешно")
        } catch (err: any) {
            const msg = err || err.toString();

            alert("Ошибка: " + msg);

        }
    }

    const handleUpdateClick = async () => {
        try {
            await UpdateService();
            alert("Обновление выполнено успешно.");
        } catch (err: any) {
            const msg = err || err.toString();
            if (msg.startsWith("__OPEN_MODAL__:")) {
                const content = msg.replace("__OPEN_MODAL__:", "");
                setEnvContent(content);
                setEnvEditing(content);
            } else {
                alert("Ошибка: " + msg);
            }
        }
    };

    const handleCheckEnv = async () => {
        try {
            const res = await GetEnvContent();
            setEnvContent(res);
            setEnvEditing(res);
        } catch (err) {
            alert("Ошибка при получении .env: " + err);
        }
    };

    const handleEnvSave = async () => {
        try {
            await SaveEnv(envEditing);
            alert(".env успешно сохранен.");
            setEnvContent(null);
        } catch (e) {
            alert("Ошибка при сохранении .env");
        }
    };

    return (
        <div className="info-b">
            <div className="info-b-header">Установка/Обновление сервиса</div>
            <div className="vertical-button-group">
                <button className="action-btn" onClick={handleUpdateClick}>
                    Проверить и обновить сервис
                </button>
                <button className="action-btn" onClick={handleCheckEnv}>
                    Проверить переменные окружения
                </button>
                <button className="action-btn" onClick={handleInstallServiceClick}>
                    Установить/Обновить сервис
                </button>
                <button className="action-btn" onClick={handleMigrateClick}>
                    Запустить миграцию
                </button>
                {/* <button className="action-btn" onClick={handleSetupPowershellClick}>
                    Настроить Powershell
                </button> */}
            </div>

            {envContent !== null && (
                <div className="modal">
                    <div className="modal-content">
                        <h3>Редактирование .env</h3>
                        <textarea
                            value={envEditing}
                            onChange={(e) => setEnvEditing(e.target.value)}
                        />
                        <button onClick={handleEnvSave}>Сохранить</button>
                        <button onClick={() => setEnvContent(null)}>Отмена</button>
                    </div>
                </div>
            )}
        </div>
    );
}

export default ContainerServiceUpdate;