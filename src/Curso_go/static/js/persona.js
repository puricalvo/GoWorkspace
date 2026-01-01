var socket=new WebSocket("ws://localhost:8000/socket")
window.onload=function(){
    $( "#txtfechanacimiento" ).datepicker({dateFormat:"dd/mm/yy"});
    pintarCombo("/listartipopersona","Nombre",
    "Idtipopersona","cboTipoPersona")
    llenarMenu()
    listar(()=>{})
}
socket.onopen=function(){
    document.getElementById("lblestado").innerHTML="Conectado"
}
socket.onclose=function(){
    document.getElementById("lblestado").innerHTML="Desconectado"
}
socket.onmessage=function(e){
    var data=e.data
    if(data=="guardarpersona" ||  data=="eliminarpersona"){

        var indiceActual=indiceActualFuncion("tabla")          
        listar(()=>{
            RecuperarPaginaActual("tabla",indiceActual)
        })
    }
}

function listar(callback){
    pintar("/listarpersona",["Id Persona","Nombre Completo",
    "Nombre Tipo Persona","Fecha Nacimiento"],
    ["Idpersona","Nombrecompleto","Nombretipopersona",
    "Fechanacimientocadena"],
    "divTabla",true,true,"Idpersona",undefined,true,false,
    true,function(){
        callback()
    });
 
}

function FiltrarNombreCompleto(){
    var nombre=get("txtnombrebuscar")
    if(nombre=="") listar()
    else{
        pintar("/filtrarpersona/"+nombre,["Id Persona","Nombre Completo",
    "Nombre Tipo Persona","Fecha Nacimiento"],
    ["Idpersona","Nombrecompleto","Nombretipopersona",
    "Fechanacimientocadena"],
    "divTabla",true,true,"Idpersona");

    }
}

function GuardarDatos(){
    var objetopersona={
        Idpersona:get("txtidpersona")==""?0:get("txtidpersona") * 1,
        Nombre:get("txtnombre"),
        Appaterno:get("txtapellidopaterno"),
        Apmaterno:get("txtapellidomaterno"),
        Idtipopersona:get("cboTipoPersona") * 1,
        Fechanacimiento:$("#txtfechanacimiento").val()
    }
    fetchPost("/guardarpersona",objetopersona,true,function(){
        alerta()
        document.getElementById("btncerrar").click()
        socket.send("guardarpersona")
    })  
    /*
    fetchPost("/guardarpersona",objetopersona)   
    */
}

function Recuperar(id){
    fetchGet("/obtenerpersona/"+id,function(res){
        sets(["txtidpersona","txtnombre","txtapellidopaterno",
    "txtapellidomaterno","cboTipoPersona","txtfechanacimiento"],
        [res.Idpersona,
            res.Nombre,res.Appaterno,
            res.Apmaterno,
            res.Idtipopersona,
            res.Fechanacimientocadena])
    })
}

function Eliminar(id){
    fetchDelete("/persona/eliminar/"+id,true,function(){
        alerta()
        socket.send("eliminarpersona")
    })
    /*
    fetchDelete("/persona/eliminar/"+id)
    */
}


/* var socket=new WebSocket("ws://localhost:8000/socket")
window.onload=function(){
    $( "#txtfechanacimiento" ).datepicker({dateFormat:"dd/mm/yy"});
    pintarCombo("/listartipopersona","Nombre",
    "Idtipopersona","cboTipoPersona")
    llenarMenu()
    listar(()=>{})
}

socket.onopen=function(){
    document.getElementById("lblestado").innerHTML="Conectado"
}

socket.onclose=function(){
    document.getElementById("lblestado").innerHTML="Desconectado"
}

socket.onmessage=function(e){
    var data = e.data
    if(data == "guardarpersona" || data == "eliminarpersona"){
         setTimeout(() => {
            var indiceActual=indiceActualFuncion("tabla")
            listar(()=>{
                RecuperarPaginaActual("tabla",indiceActual)
            })
        },100)
    }
}

function listar(callback){
    pintar("/listarpersona",["Id Persona","Nombre Completo",
    "Nombre Tipo Persona","Fecha Nacimiento"],
    ["Idpersona","Nombrecompleto","Nombretipopersona",
    "Fechanacimientocadena"],
    "divTabla",true,true,"Idpersona", undefined,true,false,true,function(){
            callback()
        });
}

function FiltrarNombreCompleto(){
    var nombre=get("txtnombrebuscar")
    if(nombre=="") listar()
    else{
        pintar("/filtrarpersona/"+nombre,["Id Persona","Nombre Completo",
    "Nombre Tipo Persona","Fecha Nacimiento"],
    ["Idpersona","Nombrecompleto","Nombretipopersona",
    "Fechanacimientocadena"],
    "divTabla",true,true,"Idpersona");

    }
}

function GuardarDatos(){
    var objetopersona={
        Idpersona:get("txtidpersona")==""?0:get("txtidpersona") * 1,
        Nombre:get("txtnombre"),
        Appaterno:get("txtapellidopaterno"),
        Apmaterno:get("txtapellidomaterno"),
        Idtipopersona:get("cboTipoPersona") * 1,
        Fechanacimiento:$("#txtfechanacimiento").datepicker("getDate")
    }
     fetchPost("/guardarpersona",objetopersona,true,function(){
      alerta()
      document.getElementById("btncerrar").click()
      socket.send("guardarpersona")
   })
    //fetchPost("/guardarpersona",objetopersona)   
}

function Recuperar(id){
    fetchGet("/obtenerpersona/"+id,function(res){
        sets(["txtidpersona","txtnombre","txtapellidopaterno",
    "txtapellidomaterno","cboTipoPersona","txtfechanacimiento"],
        [res.Idpersona,
            res.Nombre,res.Appaterno,
            res.Apmaterno,
            res.Idtipopersona,
            res.Fechanacimientocadena])
    })
}

function Eliminar(id){

     fetchDelete("/persona/eliminar/"+id,true,function(){
        alerta()
        socket.send("eliminarpersona")
    })
    //fetchDelete("/persona/eliminar/"+id) // Sin tiempo real
}
 */