var socket=new WebSocket("ws://localhost:8000/socket")
window.onload=function(){
    llenarMenu()
    listar(() => {});
}

socket.onopen=function(){
    document.getElementById("lblestado").innerHTML="Conectado"
}

socket.onclose=function(){
    document.getElementById("lblestado").innerHTML="Desconectado"
}

socket.onmessage=function(e){
        var data=e.data
        if(data=="editartiporol" || data=="agregartiporol"){
          var indiceActual=indiceActualFuncion("tabla")
          setTimeout(() => {          
            listar(()=>{
                RecuperarPaginaActual("tabla",indiceActual)
            })
            },100)
        }
    }

/* socket.onmessage=function(e){
    var data = e.data
    if(data == "editartiporol" || data == "agregartiporol"){
        
        setTimeout(() => {
            listar(() => {
               RecuperarPaginaActual("tabla",indiceActual)
            })
        },100)
    }
} */

function listar(callback){
    pintar("/listartiporoldata",["Id Tipo Rol","Nombre","Descripcion"],
        ["Idtiporol","Nombre","Descripciontiporol"],"divTabla",true,true,"Idtiporol",
        undefined,false,false,true,function(){
            callback()
        });
}

function Recuperar(id){
    window.location.href="/paginatiporol/editar/"+id
}