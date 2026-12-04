const server_input = document.getElementById("server")
const uso_p = document.getElementById("uso")

const metricas_endpoint_dashboard = document.getElementById("metricas-endpoint-dashboard")
const template_endpoint = document.getElementById("template-deshiboardi")


var metricas_endpoints


const graficos_endpoints = []
async function criar_graficos_endpoints(id, endpoint){
    const latencia = new Chart(`latencia${id}`, {
        type: "line",
        data: {
            labels: [],
            datasets: [{
                label: "Tempo de resposta (microsegundo)",
                fill: false,
                backgroundColor: "#000000",
                borderColor: "#000000",
                data: [],
            }]
        },
        options: {
            animation: false,
            events: [],
            scales: {
                yAxes: [{
                    ticks: {
                        min: 0,
                        stepSize: 1,
                        callback: function(value) {
                            return Number.isInteger(value) ? value : ''
                        }
                    }
                }]
            },
        }
    });
    const metodos = new Chart(`vidametodo${id}`, {
        type: "bar",
        data: {
            labels: [],
            datasets: [{
                label: "Total de métodos",
                backgroundColor: "#396715",
                borderColor: "#00000000",
                data: [],
            }],
        },
        options: {
            animation: false,
            events: [],
            plugins: {
                datalabels: {
                    anchor: "end",
                    align: "top",
                    offset: 2,
                    color: "#00000066",
                    font: {
                        weight: "bold",
                        size: 14
                    },
                    formatter: function(value) {
                        return value
                    }
                }
            }
        }
    });
    const status = new Chart(`vidastatus${id}`, {
        type: "bar",
        data: {
            labels: [],
            datasets: [{
                label: "Total de métodos",
                backgroundColor: "#bea608",
                borderColor: "#00000000",
                data: [],
            }],
        },
        options: {
            animation: false,
            events: [],
            plugins: {
                datalabels: {
                    anchor: "end",
                    align: "top",
                    offset: 2,
                    color: "#00000066 ",
                    font: {
                        weight: "bold",
                        size: 14
                    },
                    formatter: function(value) {
                        return value
                    }
                }
            }
        }
    });
    const infoextras = document.querySelector(`#infoextras${id}`)

    graficos_endpoints.push([endpoint, latencia, metodos, infoextras, status])

}
async function atualizar_graficos_endpoints(){
    for (let i = 0 ; i < graficos_endpoints.length; i++){
        const latencia = graficos_endpoints[i][1]
        const metodos = graficos_endpoints[i][2]
        const info_extra = graficos_endpoints[i][3]
        const status = graficos_endpoints[i][4]
        const dados = metricas_endpoints[graficos_endpoints[i][0]]

        latencia.data.labels = dados["Tempos_de_resposta"]
        latencia.data.datasets[0].data = dados["Tempos_de_resposta"]
        latencia.update()
        info_extra.innerHTML = `Resposta mais lenta: ${dados["Vida_max_tempo"]}ms <br> Tempo total: ${dados["Vida_tempo"]}ms <br> Requisições: ${dados["Vida_requests"]}`

        metodos.data.labels = Object.keys(dados["Vida_metodos"])
        metodos.data.datasets[0].data = Object.values(dados["Vida_metodos"])
        metodos.update()

        status.data.labels = Object.keys(dados["Vida_codigos_status"])
        status.data.datasets[0].data = Object.values(dados["Vida_codigos_status"])
        status.update()
    }
}
async function criar_dashboard_endpoints(){
    endpoints = Object.keys(metricas_endpoints)

    for(let i = 0; i < endpoints.length; i++){
        const endpoint = endpoints[i]
        const id = endpoint.replaceAll("/", "-")

        if (metricas_endpoint_dashboard.querySelector(`#endpoint${id}`) != null) continue
        const dashboard = template_endpoint.content.cloneNode(true)

        
        
        const metrica_graficos = dashboard.querySelector(".metricas-graficos")
        dashboard.querySelector("#mostrar").addEventListener("click", () => {
            metrica_graficos.style.display == "flex" ? metrica_graficos.style.display = "none" : metrica_graficos.style.display = "flex"
        })

        dashboard.querySelector(".grafico-latencia").id = `latencia${id}`
        dashboard.querySelector(".grafico-metodo").id = `vidametodo${id}`
        dashboard.querySelector(".grafico-status").id = `vidastatus${id}`

        dashboard.querySelector(".info-extras").id = `infoextras${id}`


        dashboard.querySelector("#titulo").textContent = `${endpoint}`
        dashboard.querySelector(".metricas-dashboard").id = `endpoint${id}`
        metricas_endpoint_dashboard.appendChild(dashboard);

        criar_graficos_endpoints(`${id}`, endpoint)
    }
}

async function processar_metricas_endpoints(){
    criar_dashboard_endpoints()
    atualizar_graficos_endpoints()
}

async function buscar_dados(){
    try{    
        const resposta = await fetch(`${server_input.value}/metricas`);
        if (!resposta.ok) {
            throw new Error(resposta.status);
        }
        const dados = await resposta.json();
        metricas_endpoints = dados
    }catch (e) {
        console.log(e)
    }

    try{
        const resposta = await fetch(`${server_input.value}/uso`);
        if (!resposta.ok) {
            throw new Error(resposta.status);
        }
        const dados = await resposta.json();
        uso_p.textContent = JSON.stringify(dados, null, 2);
        metricas_uso = dados
    } catch (e) {
        console.log(e)
    }

    processar_metricas_endpoints()
}
setInterval(buscar_dados, 80);
