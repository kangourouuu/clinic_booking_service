import { useState, useEffect } from 'react';
import { adminService } from '../../services/apiServices';

const PatientManagement = () => {
    const [patients, setPatients] = useState([]);
    const [loading, setLoading] = useState(true);
    const [error, setError] = useState(null);
    const [showCreateForm, setShowCreateForm] = useState(false);
    const [newPatient, setNewPatient] = useState({
        name: '',
        email: '',
        password: '',
        phone_number: ''
    });

    const fetchPatients = async () => {
        try {
            const response = await adminService.getPatients();
            setPatients(response.data.data);
            setLoading(false);
        } catch (err) {
            setError(err.message);
            setLoading(false);
        }
    };

    useEffect(() => {
        fetchPatients();
    }, []);

    const handleCreatePatient = async (e) => {
        e.preventDefault();
        try {
            await adminService.createPatient(newPatient);
            setNewPatient({ name: '', email: '', password: '', phone_number: '' });
            setShowCreateForm(false);
            fetchPatients();
        } catch (err) {
            setError(err.message);
        }
    };

    const handleDeletePatient = async (id) => {
        try {
            await adminService.deletePatient(id);
            fetchPatients();
        } catch (err) {
            setError(err.message);
        }
    };

    if (loading) {
        return <div>Loading...</div>;
    }

    if (error) {
        return <div>Error: {error}</div>;
    }

    return (
        <div>
            <h2 className="text-2xl font-bold mb-4">Patient Management</h2>
            <button 
                onClick={() => setShowCreateForm(!showCreateForm)}
                className="btn-primary"
            >
                {showCreateForm ? 'Cancel' : 'Create Patient'}
            </button>

            {showCreateForm && (
                <div className="card p-8 mb-6">
                    <h3 className="text-2xl font-bold mb-6 text-gray-800">Create New Patient</h3>
                    <form onSubmit={handleCreatePatient}>
                        <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
                            <label className="mb-4 block"><span className="mb-2 block text-sm font-medium text-gray-700">Name</span><input type="text" value={newPatient.name} onChange={(e) => setNewPatient({...newPatient, name: e.target.value})} className="input-field" /></label>
                            <label className="mb-4 block"><span className="mb-2 block text-sm font-medium text-gray-700">Email</span><input type="email" value={newPatient.email} onChange={(e) => setNewPatient({...newPatient, email: e.target.value})} className="input-field" /></label>
                            <label className="mb-4 block"><span className="mb-2 block text-sm font-medium text-gray-700">Password</span><input type="password" value={newPatient.password} onChange={(e) => setNewPatient({...newPatient, password: e.target.value})} className="input-field" /></label>
                            <label className="mb-4 block"><span className="mb-2 block text-sm font-medium text-gray-700">Phone Number</span><input type="text" value={newPatient.phone_number} onChange={(e) => setNewPatient({...newPatient, phone_number: e.target.value})} className="input-field" /></label>
                        </div>
                        <button type="submit" className="btn-primary">Submit</button>
                    </form>
                </div>
            )}

            <div className="card overflow-x-auto p-0">
                <table className="min-w-full leading-normal">
                    <thead>
                        <tr className="bg-gray-100 text-gray-700 uppercase text-sm leading-normal">
                            <th className="py-3 px-6 text-left">Id</th>
                            <th className="py-3 px-6 text-left">Name</th>
                            <th className="py-3 px-6 text-center">Email</th>
                            <th className="py-3 px-6 text-center">Phone</th>
                            <th className="py-3 px-6 text-center">Actions</th>
                        </tr>
                    </thead>
                    <tbody className="text-gray-600 text-sm font-light">
                        {patients.map(patient => (
                            <tr key={patient.id} className="border-b border-gray-200 hover:bg-gray-50">
                                <td className="py-3 px-6 text-left whitespace-nowrap">{patient.id}</td>
                                <td className="py-3 px-6 text-left">{patient.name}</td>
                                <td className="py-3 px-6 text-center">{patient.email}</td>
                                <td className="py-3 px-6 text-center">{patient.phone_number}</td>
                                <td className="py-3 px-6 text-center">
                                    <div className="flex item-center justify-center">
                                        <button className="w-8 h-8 rounded-full bg-primary-500 text-white flex items-center justify-center mr-2">E</button>
                                        <button onClick={() => handleDeletePatient(patient.id)} className="w-8 h-8 rounded-full bg-error-500 text-white flex items-center justify-center">D</button>
                                    </div>
                                </td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>
        </div>
    );
};

export default PatientManagement;