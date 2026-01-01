var socket=new WebSocket("ws://localhost:8000/socket")
window.onload=function(){
    llenarMenu()
    listar(()=>{})
}

socket.onopen=function(){
    document.getElementById("lblestado").innerHTML="Conectado"
}
socket.onclose=function(){
    document.getElementById("lblestado").innerHTML="Desconectado"
}

function listar(callback){
    pintar("/listarpagina",["Id Pagina","Mensaje","Ruta"],
    ["Idpagina","Mensaje","Ruta"],"divTabla",true,true,"Idpagina",
    undefined,false,false,true,function(){

        callback()
    });
}

socket.onmessage=function(e){
    var data=e.data
    if(data=="guardarpagina" || data=="eliminarpagina"){
        
        var indiceActual=indiceActualFuncion("tabla")          
            listar(()=>{
                RecuperarPaginaActual("tabla",indiceActual)
            })


    }
}

function Recuperar(id){
    fetchGet("/obtenerpagina/"+id,function(data){
        set("txtidpagina",data.Idpagina)
        set("txtmensaje",data.Mensaje)
        set("txtruta",data.Ruta)

    })
}



function guardarDatosPagina(){
    var objetopagina={
        Idpagina:get("txtidpagina")==""?0:get("txtidpagina") * 1,
        Mensaje:get("txtmensaje"),
        Ruta:get("txtruta")
    }
    fetchPost("/guardarpagina",objetopagina,true,function(){
      
        limpiar();
        socket.send("guardarpagina")
    })  
}



function Eliminar(id){

    fetchDelete("/eliminarpagina/"+id,true,function(){
        alerta()
        socket.send("eliminarpagina")
    })

    //fetchDelete("/proveedor/eliminar/"+id)
}
