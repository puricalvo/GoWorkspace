var socket=new WebSocket("ws://localhost:8000/socket")
window.onload=function () {
    llenarMenu()
    Paginar("table")
}

socket.onopen=function(){
    document.getElementById("lblestado").innerHTML="Conectado"
}

socket.onmessage=function(e){
    var data= e.data
    if(data.includes("eliminarcategoria")){
        var array = data.split("*")
        var id = array[1]
        var frm=document.getElementById("frm")
            frm.action="/categoria/eliminar/"+id
            frm.submit()
    }else if(data=="editarcategoria" || data=="agregarcategoria"){
        setTimeout(() => {
            document.location.reload()
        },100)
    }

}

socket.onclose=function(){
    document.getElementById("lblestado").innerHTML="Desconectado"
}

function mostrarAlerta(id){
    document.getElementById("txtid").value=id;
    confirmacion().then((result) => {
        if (result.value) {
            //Si, entra aca (La logica)
            /*
            var frm=document.getElementById("frm")
            frm.action="/categoria/eliminar/"+id
            frm.submit()
            */
           socket.send("eliminarcategoria*"+id)
        }
    })
}