import "../App.css"
import {ContainerSystemInfoProps} from '../types'


function ContainerInfo ({ info }: ContainerSystemInfoProps) {
    return (
        <div className="info-b">
            <div className="info-b-header">Ручные действия</div>
            <p style={{color: "black"}}><b>Перед установкой сервиса:</b></p>
            <p className="info-value">1. Необходимо обновить Windows до последней версии.</p>
            <p className="info-value">2. Нажать на кнопку "Установить Зависимости"</p>
            <p className="info-value">3. В открывшемся окне: дождаться установки, указать пользователя и пароль.</p>
            <p className="info-value">3.1. Если просит перезапустить пк после установки, необходимо его перезапустить</p>
            <p className="info-value">3.2. Далее... будет после всех тестов</p>
            <p style={{color: "black"}}><b>Установка сервиса:</b></p>
            <p className="info-value">1. Нажать на кнопку "Проверить и обновить"</p>
            <p className="info-value">2. Указать требуемое значение переменных. Узнать их можно у администратора. И нажать на кнопку сохранить.</p>
            <p className="info-value">3. Нажать на кнопку "Установить/Обновить сервис"</p>
            <p style={{color: "black"}}><b>После установки сервиса:</b></p>
            <p className="info-value">1. Нажать на кнопку "Настроить Powershell" <b>Данное приложение должно быть запущено от имени администратора!</b>
            </p>
            <p className="info-value">2. В браузере заходим по адресу 127.0.0.1:8000, если открылся сайт, все сделано верно.</p>
        </div>
    )
};

export default ContainerInfo;